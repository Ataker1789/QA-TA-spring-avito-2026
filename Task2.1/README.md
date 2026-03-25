# API-тесты для микросервиса объявлений

#### Описание
Автоматизированные тесты для API-сервиса [https://qa-internship.avito.com](https://qa-internship.avito.com)  
Покрывают создание, получение объявлений и статистику.

#### Требования
- Go 1.25.1
- Git

#### Установка и запуск

1. Склонируйте репозиторий:

   ```bash
   git clone <url-репозитория>
   cd api-tests-template

2. Установите зависимости:

    ```bash
    go mod download
    ```
3. Запустите все тесты:

    ```bash
    go test -v ./tests/scenarios/items/...
    ```
    Для запуска отдельного теста:
    ```bash
    go test -v -run TestCreateItemPositive ./tests/scenarios/items/...
    ```
    Для запуска с Allure-отчётом:
    ```bash
    go test -v ./tests/scenarios/items/... -args -alluredir=allure-results
    ```
#### Линтер
Для проверки кода используется golangci-lint. Установите его (если не установлен):

```bash
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
 ```

#### Запуск линтера из корня проекта:

```bash
golangci-lint run ./...
```

#### Allure отчёты

1.  Для генерации отчётов Allure необходимо установить Allure CLI.

2.  Запустите тесты с сохранением результатов:

```bash
go test -v ./tests/scenarios/items/... -args -alluredir=allure-results
```
Результаты сохранятся в папку allure-results.

3.  Сгенерируйте отчёт:

```bash
allure generate allure-results --clean -o allure-report
allure open allure-report
```
Отчёты о тестировании:
    
    BUGS.md — подробное описание всех найденных дефектов с классификацией по приоритетам

    TESTCASES.md — полная документация тест-кейсов с указанием техник тест-дизайна