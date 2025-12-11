# Metal Grades Parser

Парсер марочника металлов с сайта [metal-calculator.ru](https://metal-calculator.ru/).

## История создания

Этот инструмент был создан в рамках эксперимента по AI-assisted разработке. Весь код сгенерирован Claude (Cursor AI) за **3 промпта**:

1. **Исследование** — анализ сайта через браузерные инструменты, обнаружение API endpoints и понимание что контент рендерится через JavaScript в iframe (SPA)
2. **Генерация кода** — создание полноценного CLI приложения на Go с поддержкой chromedp для headless браузера
3. **Доработки** — добавление `export-html`, исправление ошибок совместимости Chrome DevTools Protocol

### Зачем?

- Практика prompt engineering для генерации production-ready кода
- Изучение парсинга SPA-приложений где контент недоступен через обычные HTTP запросы
- Работа с iframe и JavaScript-рендерингом через headless Chrome

### Интересные находки

- Сайт использует iframe с SPA внутри — обычный HTTP парсинг не работает
- API `/api/grades` отдаёт только структуру (группы → материалы → марки), но не детали
- Детальная информация рендерится на клиенте, поэтому нужен headless browser
- Chrome DevTools Protocol меняется между версиями — пришлось добавить фильтрацию некритичных ошибок

## Особенности

- Извлечение структуры марочника через API (`/api/grades`)
- Парсинг детальной информации через headless Chrome (SPA рендерится через JavaScript)
- Сохранение в SQLite базу данных
- Экспорт в JSON

## Требования

- Go 1.21+
- Google Chrome (для парсинга деталей)
- GCC (для сборки sqlite3 на Windows: `mingw-w64`)

## Сборка

```bash
cd apps/metal-grades-parser
go build -o metal-grades-parser.exe .
```

## Использование

### 1. Загрузка структуры марочника

```bash
# Загружает группы, материалы и марки в БД
./metal-grades-parser fetch-tree
```

Это загрузит:
- ~19 групп материалов (Алюминий, Бронза, Сталь и т.д.)
- ~200+ материалов
- ~1500+ марок

### 2. Парсинг детальной информации

```bash
# Парсит все непропарсенные марки (ДОЛГО!)
./metal-grades-parser parse-details

# Парсить только первые 10 марок
./metal-grades-parser parse-details --limit 10

# Парсить конкретную марку по ID
./metal-grades-parser parse-details --grade 1191

# Парсить марки из группы (например, Алюминий = 10)
./metal-grades-parser parse-details --group 10 --limit 5

# Без headless режима (откроется браузер)
./metal-grades-parser parse-details --headless=false --limit 3
```

### 3. Просмотр статистики

```bash
./metal-grades-parser stats
```

### 4. Экспорт в JSON

```bash
# Экспорт в grades_export.json
./metal-grades-parser export

# С указанием файла
./metal-grades-parser export --output my_grades.json

# Включить сырой HTML
./metal-grades-parser export --with-html
```

## Структура данных

### API /api/grades

```json
{
  "material_groups": [{"id": 10, "title": "Алюминий, сплав алюминия"}],
  "materials": [{"id": 50, "title": "Алюминиевый антифрикционный сплав", "material_group_id": 10}],
  "grades": [{"id": 1191, "title": "АСМ", "material_id": 50}]
}
```

### Детальная информация о марке

- Классификация
- Применение  
- Химический состав (Fe, Si, Mn, Al, Cu, Mg, Zn, ...)
- Механические свойства (σв, σT, δ5, ψ, KCU)
- Физические свойства (плотность, теплопроводность, ТКЛР)
- Твердость (HB)
- Предельные режимы работы

## Технические детали

### Почему chromedp?

Сайт metal-calculator.ru использует SPA (Single Page Application) внутри iframe. Детальная информация о марках НЕ доступна через API - она рендерится на клиенте через JavaScript. Поэтому для извлечения данных необходим headless browser.

### Rate Limiting

Парсер использует rate limiting: 1 запрос каждые 2 секунды для headless browser, чтобы не нагружать сервер.

### Graceful Shutdown

При получении SIGINT/SIGTERM (Ctrl+C) парсер корректно завершает работу и сохраняет прогресс.

## Флаги

```
Global:
  -d, --db string     Путь к SQLite базе данных (default "grades.db")
      --headless      Запускать Chrome в headless режиме (default true)

parse-details:
  -l, --limit int     Максимальное количество марок (0 = все)
  -g, --grade int     Парсить только указанную марку по ID
      --group int     Парсить только марки из группы
      --continue      Продолжить с непропарсенных (default true)

export:
  -o, --output string   Имя выходного файла (default "grades_export.json")
      --with-html       Включить сырой HTML в экспорт
```

## Примеры

```bash
# Полный цикл парсинга алюминиевых сплавов
./metal-grades-parser fetch-tree
./metal-grades-parser parse-details --group 10
./metal-grades-parser export --output aluminum_grades.json

# Парсинг конкретной марки АСМ (ID: 1191)
./metal-grades-parser fetch-tree  
./metal-grades-parser parse-details --grade 1191
```

