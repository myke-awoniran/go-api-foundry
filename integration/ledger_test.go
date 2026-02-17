package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/akeren/go-api-foundry/config"
	"github.com/akeren/go-api-foundry/config/router"
	"github.com/akeren/go-api-foundry/domain"
	"github.com/akeren/go-api-foundry/internal/log"
	"github.com/akeren/go-api-foundry/internal/models"
	"github.com/stretchr/testify/suite"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type LedgerAPITestSuite struct {
	suite.Suite
	db        *gorm.DB
	server    *httptest.Server
	baseURL   string
	logger    *log.Logger
	appConfig *config.ApplicationConfig
}

func (suite *LedgerAPITestSuite) SetupSuite() {
	var err error
	suite.db, err = gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	suite.Require().NoError(err)

	err = suite.db.AutoMigrate(
		&models.WaitlistEntry{},
		&models.Account{},
		&models.Transaction{},
		&models.Asset{},
		&models.AccountAsset{},
		&models.LedgerEntry{},
		&models.IdempotencyRecord{},
	)
	suite.Require().NoError(err)

	suite.logger = log.NewLoggerWithJSONOutput()
	suite.appConfig = &config.ApplicationConfig{DB: suite.db, Logger: suite.logger}

	suite.appConfig.RouterService = router.CreateRouterService(suite.logger, nil, &router.RouterConfig{
		RateLimitRequests: 100,
		RateLimitWindow:   time.Minute,
		RequestTimeout:    30 * time.Second,
	})

	domain.SetupCoreDomain(suite.appConfig)

	suite.server = httptest.NewServer(suite.appConfig.RouterService.GetEngine())
	suite.baseURL = suite.server.URL
}

func (suite *LedgerAPITestSuite) TearDownSuite() {
	if suite.server != nil {
		suite.server.Close()
	}
	if suite.db != nil {
		sqlDB, _ := suite.db.DB()
		_ = sqlDB.Close()
	}
}

func (suite *LedgerAPITestSuite) SetupTest() {
	suite.db.Exec("DELETE FROM idempotency_records")
	suite.db.Exec("DELETE FROM ledger_entries")
	suite.db.Exec("DELETE FROM ledger_transactions")
	suite.db.Exec("DELETE FROM accounts WHERE type = 'user'")
}

func (suite *LedgerAPITestSuite) createAccount(name string) string {
	body, _ := json.Marshal(map[string]any{"name": name})
	resp, err := http.Post(suite.baseURL+"/v1/ledger/accounts", "application/json", bytes.NewBuffer(body))
	suite.Require().NoError(err)
	defer resp.Body.Close()
	suite.Equal(http.StatusCreated, resp.StatusCode)

	var r map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&r)
	data := r["data"].(map[string]any)
	return data["account_id"].(string)
}

func (suite *LedgerAPITestSuite) getBalance(accountID string) int64 {
	resp, err := http.Get(suite.baseURL + "/v1/ledger/accounts/" + accountID + "/balance")
	suite.Require().NoError(err)
	defer resp.Body.Close()
	suite.Equal(http.StatusOK, resp.StatusCode)

	var r map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&r)
	data := r["data"].(map[string]any)
	return int64(data["balance"].(float64))
}

func (suite *LedgerAPITestSuite) TestDepositIdempotent() {
	acct := suite.createAccount("Alice")
	reqBody, _ := json.Marshal(map[string]any{"account_id": acct, "amount": 1000, "currency": "USD"})

	client := &http.Client{}
	makeReq := func(key string) (map[string]any, int) {
		req, _ := http.NewRequest(http.MethodPost, suite.baseURL+"/v1/ledger/deposits", bytes.NewBuffer(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		resp, err := client.Do(req)
		suite.Require().NoError(err)
		defer resp.Body.Close()
		var r map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&r)
		return r, resp.StatusCode
	}

	r1, s1 := makeReq("dep-1")
	suite.Equal(http.StatusCreated, s1)
	txn1 := r1["data"].(map[string]any)["transaction_id"].(string)

	r2, s2 := makeReq("dep-1")
	suite.Equal(http.StatusOK, s2)
	txn2 := r2["data"].(map[string]any)["transaction_id"].(string)

	suite.Equal(txn1, txn2)
	suite.Equal(int64(1000), suite.getBalance(acct))
}

func (suite *LedgerAPITestSuite) TestWithdrawInsufficientFunds() {
	acct := suite.createAccount("Bob")
	reqBody, _ := json.Marshal(map[string]any{"account_id": acct, "amount": 100, "currency": "USD"})
	client := &http.Client{}
	req, _ := http.NewRequest(http.MethodPost, suite.baseURL+"/v1/ledger/withdrawals", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "wd-1")
	resp, err := client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()
	suite.Equal(http.StatusConflict, resp.StatusCode)
}

func (suite *LedgerAPITestSuite) TestTransferAtomicAndNoDoubleSpend() {
	a := suite.createAccount("A")
	b := suite.createAccount("B")

	// Fund A with 100
	depBody, _ := json.Marshal(map[string]any{"account_id": a, "amount": 100, "currency": "USD"})
	client := &http.Client{}
	depReq, _ := http.NewRequest(http.MethodPost, suite.baseURL+"/v1/ledger/deposits", bytes.NewBuffer(depBody))
	depReq.Header.Set("Content-Type", "application/json")
	depReq.Header.Set("Idempotency-Key", "fund-a")
	depResp, err := client.Do(depReq)
	suite.Require().NoError(err)
	depResp.Body.Close()

	// Two concurrent transfers of 80 from A to B; only one should succeed.
	trBody, _ := json.Marshal(map[string]any{"from_account_id": a, "to_account_id": b, "amount": 80, "currency": "USD"})

	var wg sync.WaitGroup
	results := make([]int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			req, _ := http.NewRequest(http.MethodPost, suite.baseURL+"/v1/ledger/transfers", bytes.NewBuffer(trBody))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Idempotency-Key", "tr-"+strconv.Itoa(i))
			resp, err := client.Do(req)
			if err != nil {
				results[i] = 0
				return
			}
			defer resp.Body.Close()
			results[i] = resp.StatusCode
		}(i)
	}
	wg.Wait()

	success := 0
	conflict := 0
	for _, c := range results {
		if c == http.StatusCreated {
			success++
		}
		if c == http.StatusConflict {
			conflict++
		}
	}
	suite.Equal(1, success)
	suite.Equal(1, conflict)
	suite.Equal(int64(20), suite.getBalance(a))
	suite.Equal(int64(80), suite.getBalance(b))
}

func TestLedgerAPITestSuite(t *testing.T) {
	suite.Run(t, new(LedgerAPITestSuite))
}
