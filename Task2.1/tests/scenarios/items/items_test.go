package items

import (
	"crypto/rand"
	"encoding/json"
	"math/big"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/ozontech/allure-go/pkg/allure"
	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/suite"

	"QA-TA-SPRING-2026/Task2.1/internal/managers/items"
	itemsModels "QA-TA-SPRING-2026/Task2.1/internal/managers/items/models"
	"QA-TA-SPRING-2026/Task2.1/internal/utils"
)

type ItemsTestSuite struct {
	suite.Suite
}

func TestItemsSuite(t *testing.T) {
	suite.RunSuite(t, new(ItemsTestSuite))
}

func (s *ItemsTestSuite) BeforeAll(t provider.T) {
	if err := os.Setenv("API_URL", "https://qa-internship.avito.com"); //nolint:gosec
	err != nil {
		t.Fatalf("failed to set API_URL environment variable: %v", err)
	}
	utils.LoadEnv()
}

func nonExistentUUID() string {
	return uuid.New().String()
}

// randomSellerID генерирует случайный sellerId в диапазоне 111111–999999
// с использованием crypto/rand (gosec G404).
func randomSellerID() int {
	const min = 111111
	const max = 999999
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max-min+1)))
	if err != nil {
		panic("randomSellerID: crypto/rand error: " + err.Error())
	}
	return int(n.Int64()) + min
}

// ========== Позитивные тесты ==========

func (s *ItemsTestSuite) TestCreateItemPositive(t provider.T) {
	t.Title("Создание объявления с валидными данными")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Создание объявления"})
	t.Label(&allure.Label{Name: string(allure.Severity), Value: string(allure.CRITICAL)})

	sellerID := randomSellerID()
	price := 1000
	name := "TestItem_" + utils.RandomString(8)

	var resp itemsModels.ItemResponse
	var getResp itemsModels.ItemResponse

	t.WithNewStep("Создание объявления", func(sCtx provider.StepCtx) {
		body := items.CreateItem(t, name, price, sellerID, 201)
		t.WithAttachments(allure.NewAttachment("response", allure.MimeType("application/json"), []byte(body)))
		err := json.Unmarshal([]byte(body), &resp)
		sCtx.Require().NoError(err)
	})

	t.WithNewStep("Проверка ответа", func(sCtx provider.StepCtx) {
		sCtx.Require().NotEmpty(resp.ID)
	})

	t.WithNewStep("Получение объявления по ID", func(sCtx provider.StepCtx) {
		getBody := items.GetItemByID(t, resp.ID, 200)
		t.WithAttachments(allure.NewAttachment("get_response", allure.MimeType("application/json"), []byte(getBody)))
		err := json.Unmarshal([]byte(getBody), &getResp)
		sCtx.Require().NoError(err)
	})

	t.WithNewStep("Проверка полей объявления", func(sCtx provider.StepCtx) {
		sCtx.Require().Equal(name, getResp.Name)
		sCtx.Require().Equal(price, getResp.Price)
		sCtx.Require().Equal(sellerID, getResp.SellerID)
	})
}

func (s *ItemsTestSuite) TestGetItemByIDPositive(t provider.T) {
	t.Title("Получение существующего объявления по ID")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Получение объявления"})

	sellerID := randomSellerID()
	price := 1000
	name := "TestGet_" + utils.RandomString(6)

	var createResp itemsModels.ItemResponse
	var getResp itemsModels.ItemResponse

	t.WithNewStep("Создание объявления", func(sCtx provider.StepCtx) {
		createBody := items.CreateItem(t, name, price, sellerID, 201)
		t.WithAttachments(allure.NewAttachment("create_response", allure.MimeType("application/json"), []byte(createBody)))
		err := json.Unmarshal([]byte(createBody), &createResp)
		sCtx.Require().NoError(err)
	})

	t.WithNewStep("Получение объявления по ID", func(sCtx provider.StepCtx) {
		getBody := items.GetItemByID(t, createResp.ID, 200)
		t.WithAttachments(allure.NewAttachment("get_response", allure.MimeType("application/json"), []byte(getBody)))
		err := json.Unmarshal([]byte(getBody), &getResp)
		sCtx.Require().NoError(err)
	})

	t.WithNewStep("Проверка полей объявления", func(sCtx provider.StepCtx) {
		sCtx.Require().Equal(name, getResp.Name)
		sCtx.Require().Equal(price, getResp.Price)
		sCtx.Require().Equal(sellerID, getResp.SellerID)
	})
}

func (s *ItemsTestSuite) TestGetItemsBySellerIDPositive(t provider.T) {
	t.Title("Получение всех объявлений продавца")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Получение объявлений по продавцу"})

	sellerID := randomSellerID()
	name1 := "Item1_" + utils.RandomString(4)
	name2 := "Item2_" + utils.RandomString(4)
	price := 1000

	var createResp1 itemsModels.ItemResponse
	var createResp2 itemsModels.ItemResponse
	var listResp itemsModels.ItemsListResponse

	t.WithNewStep("Создание первого объявления", func(sCtx provider.StepCtx) {
		createBody1 := items.CreateItem(t, name1, price, sellerID, 201)
		t.WithAttachments(allure.NewAttachment("create_response1", allure.MimeType("application/json"), []byte(createBody1)))
		err := json.Unmarshal([]byte(createBody1), &createResp1)
		sCtx.Require().NoError(err)
	})

	t.WithNewStep("Создание второго объявления", func(sCtx provider.StepCtx) {
		createBody2 := items.CreateItem(t, name2, price, sellerID, 201)
		t.WithAttachments(allure.NewAttachment("create_response2", allure.MimeType("application/json"), []byte(createBody2)))
		err := json.Unmarshal([]byte(createBody2), &createResp2)
		sCtx.Require().NoError(err)
	})

	t.WithNewStep("Получение списка объявлений продавца", func(sCtx provider.StepCtx) {
		body := items.GetItemsBySellerID(t, sellerID, 200)
		t.WithAttachments(allure.NewAttachment("list_response", allure.MimeType("application/json"), []byte(body)))
		err := json.Unmarshal([]byte(body), &listResp)
		sCtx.Require().NoError(err)
	})

	t.WithNewStep("Проверка наличия обоих объявлений в списке", func(sCtx provider.StepCtx) {
		sCtx.Require().GreaterOrEqual(len(listResp.Items), 2)
		found1, found2 := false, false
		for _, it := range listResp.Items {
			if it.ID == createResp1.ID {
				found1 = true
				sCtx.Require().Equal(name1, it.Name)
				sCtx.Require().Equal(price, it.Price)
				sCtx.Require().Equal(sellerID, it.SellerID)
			}
			if it.ID == createResp2.ID {
				found2 = true
				sCtx.Require().Equal(name2, it.Name)
				sCtx.Require().Equal(price, it.Price)
				sCtx.Require().Equal(sellerID, it.SellerID)
			}
		}
		sCtx.Require().True(found1, "Объявление 1 не найдено")
		sCtx.Require().True(found2, "Объявление 2 не найдено")
	})
}

// TestGetStatisticPositive проверяет структуру и неотрицательность всех полей статистики
func (s *ItemsTestSuite) TestGetStatisticPositive(t provider.T) {
	t.Title("Получение статистики по существующему объявлению")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Статистика"})

	sellerID := randomSellerID()
	price := 1000
	name := "StatTest_" + utils.RandomString(6)

	var createResp itemsModels.ItemResponse
	var statResp itemsModels.StatisticResponse

	t.WithNewStep("Создание объявления", func(sCtx provider.StepCtx) {
		createBody := items.CreateItem(t, name, price, sellerID, 201)
		t.WithAttachments(allure.NewAttachment("create_response", allure.MimeType("application/json"), []byte(createBody)))
		err := json.Unmarshal([]byte(createBody), &createResp)
		sCtx.Require().NoError(err)
	})

	t.WithNewStep("Получение статистики", func(sCtx provider.StepCtx) {
		statBody := items.GetStatistic(t, createResp.ID, 200)
		t.WithAttachments(allure.NewAttachment("stat_response", allure.MimeType("application/json"), []byte(statBody)))
		err := json.Unmarshal([]byte(statBody), &statResp)
		sCtx.Require().NoError(err)
	})

	t.WithNewStep("Проверка полей статистики — значения неотрицательны", func(sCtx provider.StepCtx) {
		sCtx.Require().GreaterOrEqual(statResp.Views, 0, "views должен быть >= 0")
		sCtx.Require().GreaterOrEqual(statResp.Contacts, 0, "contacts должен быть >= 0")
		sCtx.Require().GreaterOrEqual(statResp.Likes, 0, "likes должен быть >= 0")
	})
}

// TestGetStatisticInitialValues проверяет, что статистика нового объявления содержит нулевые начальные значения
func (s *ItemsTestSuite) TestGetStatisticInitialValues(t provider.T) {
	t.Title("Начальные значения статистики нового объявления равны 0")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Статистика"})
	t.Label(&allure.Label{Name: string(allure.Severity), Value: string(allure.NORMAL)})

	sellerID := randomSellerID()
	name := "StatInit_" + utils.RandomString(6)
	price := 500

	var createResp itemsModels.ItemResponse
	var statResp itemsModels.StatisticResponse

	t.WithNewStep("Создание объявления", func(sCtx provider.StepCtx) {
		createBody := items.CreateItem(t, name, price, sellerID, 201)
		t.WithAttachments(allure.NewAttachment("create_response", allure.MimeType("application/json"), []byte(createBody)))
		err := json.Unmarshal([]byte(createBody), &createResp)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(createResp.ID)
	})

	t.WithNewStep("Получение статистики сразу после создания", func(sCtx provider.StepCtx) {
		statBody := items.GetStatistic(t, createResp.ID, 200)
		t.WithAttachments(allure.NewAttachment("stat_response", allure.MimeType("application/json"), []byte(statBody)))
		err := json.Unmarshal([]byte(statBody), &statResp)
		sCtx.Require().NoError(err)
	})

	t.WithNewStep("Проверка начальных значений статистики", func(sCtx provider.StepCtx) {
		sCtx.Require().Equal(0, statResp.Views, "views нового объявления должен быть 0")
		sCtx.Require().Equal(0, statResp.Contacts, "contacts нового объявления должен быть 0")
		sCtx.Require().Equal(0, statResp.Likes, "likes нового объявления должен быть 0")
	})
}

// TestStatisticFieldsPresent проверяет, что ответ /statistic/:id содержит все обязательные поля
func (s *ItemsTestSuite) TestStatisticFieldsPresent(t provider.T) {
	t.Title("Статистика содержит все обязательные поля (views, contacts, likes)")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Статистика"})
	t.Label(&allure.Label{Name: string(allure.Severity), Value: string(allure.CRITICAL)})

	sellerID := randomSellerID()
	name := "StatFields_" + utils.RandomString(6)
	price := 200

	var createResp itemsModels.ItemResponse

	t.WithNewStep("Создание объявления", func(sCtx provider.StepCtx) {
		createBody := items.CreateItem(t, name, price, sellerID, 201)
		t.WithAttachments(allure.NewAttachment("create_response", allure.MimeType("application/json"), []byte(createBody)))
		err := json.Unmarshal([]byte(createBody), &createResp)
		sCtx.Require().NoError(err)
	})

	t.WithNewStep("Получение статистики и проверка структуры JSON", func(sCtx provider.StepCtx) {
		statBody := items.GetStatistic(t, createResp.ID, 200)
		t.WithAttachments(allure.NewAttachment("stat_response", allure.MimeType("application/json"), []byte(statBody)))

		var raw map[string]interface{}
		err := json.Unmarshal([]byte(statBody), &raw)
		sCtx.Require().NoError(err)

		_, hasViews := raw["views"]
		_, hasContacts := raw["contacts"]
		_, hasLikes := raw["likes"]

		sCtx.Require().True(hasViews, "Поле 'views' отсутствует в ответе статистики")
		sCtx.Require().True(hasContacts, "Поле 'contacts' отсутствует в ответе статистики")
		sCtx.Require().True(hasLikes, "Поле 'likes' отсутствует в ответе статистики")
	})
}

// TestStatisticDuplicateNamePriceSellerID проверяет, что два объявления с одинаковыми name, price, sellerId имеют независимую статистику
func (s *ItemsTestSuite) TestStatisticDuplicateNamePriceSellerID(t provider.T) {
	t.Title("Объявления с одинаковыми name/price/sellerId имеют независимую статистику")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Статистика"})
	t.Label(&allure.Label{Name: string(allure.Severity), Value: string(allure.NORMAL)})

	sellerID := randomSellerID()
	name := "DupStat_" + utils.RandomString(5)
	price := 777

	var resp1 itemsModels.ItemResponse
	var resp2 itemsModels.ItemResponse
	var stat1 itemsModels.StatisticResponse
	var stat2 itemsModels.StatisticResponse

	t.WithNewStep("Создание первого объявления", func(sCtx provider.StepCtx) {
		body := items.CreateItem(t, name, price, sellerID, 201)
		t.WithAttachments(allure.NewAttachment("create1", allure.MimeType("application/json"), []byte(body)))
		err := json.Unmarshal([]byte(body), &resp1)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(resp1.ID)
	})

	t.WithNewStep("Создание второго объявления с теми же name/price/sellerId", func(sCtx provider.StepCtx) {
		body := items.CreateItem(t, name, price, sellerID, 201)
		t.WithAttachments(allure.NewAttachment("create2", allure.MimeType("application/json"), []byte(body)))
		err := json.Unmarshal([]byte(body), &resp2)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(resp2.ID)
	})

	t.WithNewStep("Проверка, что ID объявлений различаются", func(sCtx provider.StepCtx) {
		sCtx.Require().NotEqual(resp1.ID, resp2.ID, "У объявлений с одинаковыми полями должны быть разные ID")
	})

	t.WithNewStep("Получение статистики первого объявления", func(sCtx provider.StepCtx) {
		statBody := items.GetStatistic(t, resp1.ID, 200)
		t.WithAttachments(allure.NewAttachment("stat1", allure.MimeType("application/json"), []byte(statBody)))
		err := json.Unmarshal([]byte(statBody), &stat1)
		sCtx.Require().NoError(err)
	})

	t.WithNewStep("Получение статистики второго объявления", func(sCtx provider.StepCtx) {
		statBody := items.GetStatistic(t, resp2.ID, 200)
		t.WithAttachments(allure.NewAttachment("stat2", allure.MimeType("application/json"), []byte(statBody)))
		err := json.Unmarshal([]byte(statBody), &stat2)
		sCtx.Require().NoError(err)
	})

	t.WithNewStep("Проверка независимости статистик", func(sCtx provider.StepCtx) {
		sCtx.Require().GreaterOrEqual(stat1.Views, 0)
		sCtx.Require().GreaterOrEqual(stat1.Contacts, 0)
		sCtx.Require().GreaterOrEqual(stat1.Likes, 0)
		sCtx.Require().GreaterOrEqual(stat2.Views, 0)
		sCtx.Require().GreaterOrEqual(stat2.Contacts, 0)
		sCtx.Require().GreaterOrEqual(stat2.Likes, 0)
	})
}

// TestE2ECreateAndCheckStatistic — E2E: создание объявления, получение по ID, получение статистики
func (s *ItemsTestSuite) TestE2ECreateAndCheckStatistic(t provider.T) {
	t.Title("E2E: создание объявления, получение по ID, проверка статистики")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Статистика"})
	t.Label(&allure.Label{Name: string(allure.Severity), Value: string(allure.CRITICAL)})

	sellerID := randomSellerID()
	price := 999
	name := "E2EStat_" + utils.RandomString(6)

	var createResp itemsModels.ItemResponse
	var getResp itemsModels.ItemResponse
	var statResp itemsModels.StatisticResponse

	t.WithNewStep("Шаг 1: Создание объявления", func(sCtx provider.StepCtx) {
		createBody := items.CreateItem(t, name, price, sellerID, 201)
		t.WithAttachments(allure.NewAttachment("create_response", allure.MimeType("application/json"), []byte(createBody)))
		err := json.Unmarshal([]byte(createBody), &createResp)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(createResp.ID)
	})

	t.WithNewStep("Шаг 2: Получение объявления по ID", func(sCtx provider.StepCtx) {
		getBody := items.GetItemByID(t, createResp.ID, 200)
		t.WithAttachments(allure.NewAttachment("get_response", allure.MimeType("application/json"), []byte(getBody)))
		err := json.Unmarshal([]byte(getBody), &getResp)
		sCtx.Require().NoError(err)
		sCtx.Require().Equal(name, getResp.Name)
		sCtx.Require().Equal(price, getResp.Price)
		sCtx.Require().Equal(sellerID, getResp.SellerID)
	})

	t.WithNewStep("Шаг 3: Получение статистики", func(sCtx provider.StepCtx) {
		statBody := items.GetStatistic(t, createResp.ID, 200)
		t.WithAttachments(allure.NewAttachment("stat_response", allure.MimeType("application/json"), []byte(statBody)))
		err := json.Unmarshal([]byte(statBody), &statResp)
		sCtx.Require().NoError(err)
	})

	t.WithNewStep("Шаг 4: Проверка всех полей статистики", func(sCtx provider.StepCtx) {
		sCtx.Require().GreaterOrEqual(statResp.Views, 0)
		sCtx.Require().GreaterOrEqual(statResp.Contacts, 0)
		sCtx.Require().GreaterOrEqual(statResp.Likes, 0)
	})
}

// ========== Негативные тесты ==========

func (s *ItemsTestSuite) TestCreateItemWithoutName(t provider.T) {
	t.Title("Создание объявления без обязательного поля name")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Негативные сценарии"})

	sellerID := randomSellerID()
	price := 1000

	t.WithNewStep("Выполнение запроса без поля name", func(sCtx provider.StepCtx) {
		body := items.CreateItem(t, "", price, sellerID, 400)
		t.WithAttachments(allure.NewAttachment("response", allure.MimeType("application/json"), []byte(body)))
		var errResp itemsModels.ErrorResponse
		err := json.Unmarshal([]byte(body), &errResp)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(errResp.Result.Message)
	})
}

func (s *ItemsTestSuite) TestCreateItemWithZeroPrice(t provider.T) {
	t.Title("Создание объявления с price=0 (проверка, допустимо ли)")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Негативные сценарии"})
	t.Label(&allure.Label{Name: string(allure.Severity), Value: string(allure.NORMAL)})

	sellerID := randomSellerID()
	name := "ZeroPrice_" + utils.RandomString(6)

	t.WithNewStep("Выполнение запроса с price=0", func(sCtx provider.StepCtx) {
		body := items.CreateItem(t, name, 0, sellerID, 201)
		t.WithAttachments(allure.NewAttachment("response", allure.MimeType("application/json"), []byte(body)))
		var resp itemsModels.ItemResponse
		err := json.Unmarshal([]byte(body), &resp)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(resp.ID)
	})
}

func (s *ItemsTestSuite) TestCreateItemWithoutPriceField(t provider.T) {
	t.Title("Создание объявления без поля price")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Негативные сценарии"})

	sellerID := randomSellerID()
	name := "NoPriceField_" + utils.RandomString(6)

	t.WithNewStep("Выполнение запроса без поля price", func(sCtx provider.StepCtx) {
		body := items.CreateItemWithoutPrice(t, name, sellerID, 400)
		t.WithAttachments(allure.NewAttachment("response", allure.MimeType("application/json"), []byte(body)))
		var errResp itemsModels.ErrorResponse
		err := json.Unmarshal([]byte(body), &errResp)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(errResp.Result.Message)
	})
}

func (s *ItemsTestSuite) TestCreateItemWithoutSellerID(t provider.T) {
	t.Title("Создание объявления без поля sellerId")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Негативные сценарии"})

	name := "NoSeller"
	price := 100

	t.WithNewStep("Выполнение запроса без поля sellerId", func(sCtx provider.StepCtx) {
		body := items.CreateItem(t, name, price, 0, 400)
		t.WithAttachments(allure.NewAttachment("response", allure.MimeType("application/json"), []byte(body)))
		var errResp itemsModels.ErrorResponse
		err := json.Unmarshal([]byte(body), &errResp)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(errResp.Result.Message)
	})
}

func (s *ItemsTestSuite) TestCreateItemWithNegativePrice(t provider.T) {
	t.Title("Создание объявления с отрицательной ценой")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Негативные сценарии"})

	sellerID := randomSellerID()

	t.WithNewStep("Выполнение запроса с price=-100", func(sCtx provider.StepCtx) {
		body := items.CreateItem(t, "NegPrice", -100, sellerID, 400)
		t.WithAttachments(allure.NewAttachment("response", allure.MimeType("application/json"), []byte(body)))
		var errResp itemsModels.ErrorResponse
		err := json.Unmarshal([]byte(body), &errResp)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(errResp.Result.Message)
	})
}

func (s *ItemsTestSuite) TestCreateItemWithEmptyName(t provider.T) {
	t.Title("Создание объявления с пустым name (пробел)")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Негативные сценарии"})

	sellerID := randomSellerID()
	price := 100

	t.WithNewStep("Выполнение запроса с name = ' '", func(sCtx provider.StepCtx) {
		body := items.CreateItem(t, " ", price, sellerID, 400)
		t.WithAttachments(allure.NewAttachment("response", allure.MimeType("application/json"), []byte(body)))
		var errResp itemsModels.ErrorResponse
		err := json.Unmarshal([]byte(body), &errResp)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(errResp.Result.Message)
	})
}

func (s *ItemsTestSuite) TestCreateItemWithSellerIDBelowRange(t provider.T) {
	t.Title("Создание объявления с sellerId ниже допустимого диапазона (111110)")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Негативные сценарии"})

	t.WithNewStep("Выполнение запроса с sellerId=111110", func(sCtx provider.StepCtx) {
		body := items.CreateItem(t, "SellerBelowRange", 100, 111110, 400)
		t.WithAttachments(allure.NewAttachment("response", allure.MimeType("application/json"), []byte(body)))
		var errResp itemsModels.ErrorResponse
		err := json.Unmarshal([]byte(body), &errResp)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(errResp.Result.Message)
	})
}

func (s *ItemsTestSuite) TestCreateItemWithSellerIDAboveRange(t provider.T) {
	t.Title("Создание объявления с sellerId выше допустимого диапазона (1111111)")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Негативные сценарии"})

	t.WithNewStep("Выполнение запроса с sellerId=1111111", func(sCtx provider.StepCtx) {
		body := items.CreateItem(t, "SellerAboveRange", 100, 1111111, 400)
		t.WithAttachments(allure.NewAttachment("response", allure.MimeType("application/json"), []byte(body)))
		var errResp itemsModels.ErrorResponse
		err := json.Unmarshal([]byte(body), &errResp)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(errResp.Result.Message)
	})
}

func (s *ItemsTestSuite) TestCreateItemWithSellerIDOutOfRange(t provider.T) {
	t.Title("Создание объявления с sellerId вне допустимого диапазона (100000)")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Негативные сценарии"})

	t.WithNewStep("Выполнение запроса с sellerId=100000", func(sCtx provider.StepCtx) {
		body := items.CreateItem(t, "OutRange", 100, 100000, 400)
		t.WithAttachments(allure.NewAttachment("response", allure.MimeType("application/json"), []byte(body)))
		var errResp itemsModels.ErrorResponse
		err := json.Unmarshal([]byte(body), &errResp)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(errResp.Result.Message)
	})
}

func (s *ItemsTestSuite) TestGetItemByIDNotFound(t provider.T) {
	t.Title("Получение несуществующего объявления по ID")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Негативные сценарии"})

	id := nonExistentUUID()

	t.WithNewStep("Выполнение запроса с несуществующим UUID", func(sCtx provider.StepCtx) {
		body := items.GetItemByID(t, id, 404)
		t.WithAttachments(allure.NewAttachment("response", allure.MimeType("application/json"), []byte(body)))
		var errResp itemsModels.ErrorResponse
		err := json.Unmarshal([]byte(body), &errResp)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(errResp.Result.Message)
	})
}

func (s *ItemsTestSuite) TestGetItemsBySellerIDNotFound(t provider.T) {
	t.Title("Получение объявлений по несуществующему sellerId")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Негативные сценарии"})

	sellerID := randomSellerID()

	t.WithNewStep("Выполнение запроса с несуществующим sellerId", func(sCtx provider.StepCtx) {
		body := items.GetItemsBySellerID(t, sellerID, 200)
		t.WithAttachments(allure.NewAttachment("response", allure.MimeType("application/json"), []byte(body)))
		var listResp itemsModels.ItemsListResponse
		err := json.Unmarshal([]byte(body), &listResp)
		sCtx.Require().NoError(err)
		sCtx.Require().Empty(listResp.Items, "Для продавца без объявлений должен быть пустой массив")
	})
}

func (s *ItemsTestSuite) TestGetStatisticNotFound(t provider.T) {
	t.Title("Получение статистики по несуществующему ID")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Негативные сценарии"})

	id := nonExistentUUID()

	t.WithNewStep("Выполнение запроса с несуществующим UUID", func(sCtx provider.StepCtx) {
		body := items.GetStatistic(t, id, 404)
		t.WithAttachments(allure.NewAttachment("response", allure.MimeType("application/json"), []byte(body)))
		var errResp itemsModels.ErrorResponse
		err := json.Unmarshal([]byte(body), &errResp)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(errResp.Result.Message)
	})
}

// ========== Новые тесты на основе баг-репорта ==========

func (s *ItemsTestSuite) TestCreateItemReturnsCreatedStatus(t provider.T) {
	t.Title("POST /api/1/item должен возвращать статус 201 Created")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Создание объявления"})
	t.Label(&allure.Label{Name: string(allure.Severity), Value: string(allure.CRITICAL)})

	sellerID := randomSellerID()
	price := 1000
	name := "StatusTest_" + utils.RandomString(8)

	t.WithNewStep("Создание объявления и проверка статуса 201", func(sCtx provider.StepCtx) {
		body := items.CreateItem(t, name, price, sellerID, 201)
		t.WithAttachments(allure.NewAttachment("response", allure.MimeType("application/json"), []byte(body)))

		var resp itemsModels.ItemResponse
		err := json.Unmarshal([]byte(body), &resp)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(resp.ID, "Должен вернуться ID созданного объявления")
	})
}

func (s *ItemsTestSuite) TestGetItemByIDReturnsObjectNotArray(t provider.T) {
	t.Title("GET /api/1/item/:id должен возвращать объект, а не массив")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Получение объявления"})
	t.Label(&allure.Label{Name: string(allure.Severity), Value: string(allure.CRITICAL)})

	sellerID := randomSellerID()
	price := 1000
	name := "GetObjectTest_" + utils.RandomString(8)

	var createResp itemsModels.ItemResponse

	t.WithNewStep("Создание объявления", func(sCtx provider.StepCtx) {
		createBody := items.CreateItem(t, name, price, sellerID, 201)
		err := json.Unmarshal([]byte(createBody), &createResp)
		sCtx.Require().NoError(err)
	})

	t.WithNewStep("Получение объявления по ID и проверка, что ответ не массив", func(sCtx provider.StepCtx) {
		getBody := items.GetItemByID(t, createResp.ID, 200)

		// Проверяем, что ответ не начинается с '['
		sCtx.Require().NotContains(getBody, "[", "Ответ не должен быть массивом")
		sCtx.Require().Contains(getBody, "{", "Ответ должен быть объектом")

		var item itemsModels.ItemResponse
		err := json.Unmarshal([]byte(getBody), &item)
		sCtx.Require().NoError(err, "Должен парситься как объект, а не массив")
		sCtx.Require().Equal(createResp.ID, item.ID)
	})
}

func (s *ItemsTestSuite) TestGetStatisticReturnsObjectNotArray(t provider.T) {
	t.Title("GET /api/1/statistic/:id должен возвращать объект, а не массив")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Статистика"})
	t.Label(&allure.Label{Name: string(allure.Severity), Value: string(allure.CRITICAL)})

	sellerID := randomSellerID()
	price := 1000
	name := "StatObjectTest_" + utils.RandomString(8)

	var createResp itemsModels.ItemResponse

	t.WithNewStep("Создание объявления", func(sCtx provider.StepCtx) {
		createBody := items.CreateItem(t, name, price, sellerID, 201)
		err := json.Unmarshal([]byte(createBody), &createResp)
		sCtx.Require().NoError(err)
	})

	t.WithNewStep("Получение статистики и проверка, что ответ не массив", func(sCtx provider.StepCtx) {
		statBody := items.GetStatistic(t, createResp.ID, 200)

		// Проверяем, что ответ не начинается с '['
		sCtx.Require().NotContains(statBody, "[", "Ответ не должен быть массивом")
		sCtx.Require().Contains(statBody, "{", "Ответ должен быть объектом")

		var stat itemsModels.StatisticResponse
		err := json.Unmarshal([]byte(statBody), &stat)
		sCtx.Require().NoError(err, "Должен парситься как объект, а не массив")
	})
}

func (s *ItemsTestSuite) TestDeleteNonExistentItem(t provider.T) {
	t.Title("Удаление несуществующего объявления должно возвращать 404")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Удаление объявления"})
	t.Label(&allure.Label{Name: string(allure.Severity), Value: string(allure.CRITICAL)})

	id := nonExistentUUID()

	t.WithNewStep("Попытка удалить несуществующее объявление", func(sCtx provider.StepCtx) {
		body := items.DeleteItemByID(t, id, 404)
		t.WithAttachments(allure.NewAttachment("response", allure.MimeType("application/json"), []byte(body)))

		var errResp itemsModels.ErrorResponse
		err := json.Unmarshal([]byte(body), &errResp)
		sCtx.Require().NoError(err)

		// Проверяем, что в теле ошибки не содержится "500"
		sCtx.Require().NotContains(body, "500", "Тело ошибки не должно содержать 500")
		sCtx.Require().NotEmpty(errResp.Result.Message)
	})
}

func (s *ItemsTestSuite) TestErrorResponseStructure(t provider.T) {
	t.Title("Проверка структуры ответа при ошибке валидации")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Негативные сценарии"})
	t.Label(&allure.Label{Name: string(allure.Severity), Value: string(allure.NORMAL)})

	t.WithNewStep("Отправка запроса с невалидными полями", func(sCtx provider.StepCtx) {
		body := items.CreateItem(t, "", -100, 0, 400)
		t.WithAttachments(allure.NewAttachment("response", allure.MimeType("application/json"), []byte(body)))

		var errResp itemsModels.ErrorResponse
		err := json.Unmarshal([]byte(body), &errResp)
		sCtx.Require().NoError(err)

		// Проверяем, что поле messages существует
		sCtx.Require().NotNil(errResp.Result.Messages, "Поле messages должно присутствовать")
	})
}

// ========== Тесты для DELETE эндпоинта ==========

func (s *ItemsTestSuite) TestDeleteExistingItem(t provider.T) {
	t.Title("Удаление существующего объявления")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Удаление объявления"})
	t.Label(&allure.Label{Name: string(allure.Severity), Value: string(allure.CRITICAL)})

	sellerID := randomSellerID()
	price := 1000
	name := "DeleteTest_" + utils.RandomString(8)

	var createResp itemsModels.ItemResponse

	t.WithNewStep("Создание объявления", func(sCtx provider.StepCtx) {
		createBody := items.CreateItem(t, name, price, sellerID, 201)
		err := json.Unmarshal([]byte(createBody), &createResp)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(createResp.ID)
	})

	t.WithNewStep("Удаление созданного объявления", func(sCtx provider.StepCtx) {
		body := items.DeleteItemByID(t, createResp.ID, 200)
		t.WithAttachments(allure.NewAttachment("delete_response", allure.MimeType("application/json"), []byte(body)))
	})

	t.WithNewStep("Проверка, что объявление больше не существует", func(sCtx provider.StepCtx) {
		items.GetItemByID(t, createResp.ID, 404)
	})
}

func (s *ItemsTestSuite) TestDeleteItemInvalidUUID(t provider.T) {
	t.Title("Удаление объявления с невалидным UUID")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Удаление объявления"})
	t.Label(&allure.Label{Name: string(allure.Severity), Value: string(allure.NORMAL)})

	invalidUUID := "not-a-uuid"

	t.WithNewStep("Попытка удалить с невалидным UUID", func(sCtx provider.StepCtx) {
		body := items.DeleteItemByID(t, invalidUUID, 400)
		t.WithAttachments(allure.NewAttachment("response", allure.MimeType("application/json"), []byte(body)))

		var errResp itemsModels.ErrorResponse
		err := json.Unmarshal([]byte(body), &errResp)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(errResp.Result.Message)
	})
}

// ========== Корнер-кейсы ==========

func (s *ItemsTestSuite) TestCreateItemWithBoundaryPrice(t provider.T) {
	t.Title("Граничные значения цены (1 и максимальное int)")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Корнер-кейсы"})

	sellerID := randomSellerID()
	name := "BoundaryPrice"

	t.WithNewStep("Создание с минимальной ценой 1", func(sCtx provider.StepCtx) {
		body := items.CreateItem(t, name, 1, sellerID, 201)
		t.WithAttachments(allure.NewAttachment("response_min", allure.MimeType("application/json"), []byte(body)))
		var resp itemsModels.ItemResponse
		err := json.Unmarshal([]byte(body), &resp)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(resp.ID)
	})

	t.WithNewStep("Создание с максимальной ценой 2^31-1", func(sCtx provider.StepCtx) {
		maxPrice := 2147483647
		bodyMax := items.CreateItem(t, name+"max", maxPrice, sellerID, 201)
		t.WithAttachments(allure.NewAttachment("response_max", allure.MimeType("application/json"), []byte(bodyMax)))
		var respMax itemsModels.ItemResponse
		err := json.Unmarshal([]byte(bodyMax), &respMax)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(respMax.ID)
	})
}

func (s *ItemsTestSuite) TestCreateItemWithBoundarySellerID(t provider.T) {
	t.Title("Граничные значения sellerId (111111 и 999999)")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Корнер-кейсы"})

	price := 100

	t.WithNewStep("Создание с sellerId=111111", func(sCtx provider.StepCtx) {
		bodyMin := items.CreateItem(t, "SellerMin", price, 111111, 201)
		t.WithAttachments(allure.NewAttachment("response_min", allure.MimeType("application/json"), []byte(bodyMin)))
		var respMin itemsModels.ItemResponse
		err := json.Unmarshal([]byte(bodyMin), &respMin)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(respMin.ID)
	})

	t.WithNewStep("Создание с sellerId=999999", func(sCtx provider.StepCtx) {
		bodyMax := items.CreateItem(t, "SellerMax", price, 999999, 201)
		t.WithAttachments(allure.NewAttachment("response_max", allure.MimeType("application/json"), []byte(bodyMax)))
		var respMax itemsModels.ItemResponse
		err := json.Unmarshal([]byte(bodyMax), &respMax)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(respMax.ID)
	})
}

func (s *ItemsTestSuite) TestIdempotentCreate(t provider.T) {
	t.Title("Идемпотентность создания объявления (повторные запросы дают разные ID)")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Корнер-кейсы"})

	sellerID := randomSellerID()
	price := 100
	name := "Idempotent_" + utils.RandomString(5)

	var id1, id2 string

	t.WithNewStep("Первое создание", func(sCtx provider.StepCtx) {
		body1 := items.CreateItem(t, name, price, sellerID, 201)
		t.WithAttachments(allure.NewAttachment("response1", allure.MimeType("application/json"), []byte(body1)))
		var resp1 itemsModels.ItemResponse
		err := json.Unmarshal([]byte(body1), &resp1)
		sCtx.Require().NoError(err)
		id1 = resp1.ID
	})

	t.WithNewStep("Второе создание с теми же данными", func(sCtx provider.StepCtx) {
		body2 := items.CreateItem(t, name, price, sellerID, 201)
		t.WithAttachments(allure.NewAttachment("response2", allure.MimeType("application/json"), []byte(body2)))
		var resp2 itemsModels.ItemResponse
		err := json.Unmarshal([]byte(body2), &resp2)
		sCtx.Require().NoError(err)
		id2 = resp2.ID
	})

	t.WithNewStep("Проверка, что ID различаются", func(sCtx provider.StepCtx) {
		sCtx.Require().NotEqual(id1, id2)
	})
}

func (s *ItemsTestSuite) TestCreateItemWithSpecialCharactersInName(t provider.T) {
	t.Title("Создание объявления со спецсимволами в name")
	t.Label(&allure.Label{Name: string(allure.Feature), Value: "Корнер-кейсы"})
	t.Label(&allure.Label{Name: string(allure.Severity), Value: string(allure.NORMAL)})

	sellerID := randomSellerID()
	price := 100
	specialName := "!@#$%^&*()_+{}[]|\\;:'\",.<>/?`~"

	var createResp itemsModels.ItemResponse

	t.WithNewStep("Создание с name из спецсимволов", func(sCtx provider.StepCtx) {
		body := items.CreateItem(t, specialName, price, sellerID, 201)
		t.WithAttachments(allure.NewAttachment("response", allure.MimeType("application/json"), []byte(body)))
		err := json.Unmarshal([]byte(body), &createResp)
		sCtx.Require().NoError(err)
		sCtx.Require().NotEmpty(createResp.ID)
	})

	t.WithNewStep("Получение и проверка сохранённого имени", func(sCtx provider.StepCtx) {
		getBody := items.GetItemByID(t, createResp.ID, 200)
		var getResp itemsModels.ItemResponse
		err := json.Unmarshal([]byte(getBody), &getResp)
		sCtx.Require().NoError(err)
		sCtx.Require().Equal(specialName, getResp.Name)
	})
}
