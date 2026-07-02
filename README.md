# AccBuyer — платформа совместных закупок

Монорепозиторий курсовой работы.

| Каталог | Назначение |
|---------|------------|
| `backend/` | API на **Go** (chi, pgx, PostgreSQL) |
| `frontend/` | **React + Vite + TypeScript** |
| `deploy/` | **Docker Compose** |

## Локально (без Docker)

```bash
# PostgreSQL на порту 5433 (или поправьте DATABASE_URL)
cd backend
go run ./cmd/api

cd frontend
npm install
npm run dev
```

Демо: `demo@accbuyer.local` / `demo1234`

## Docker Compose

```bash
cp deploy/env/accbuyer-db.env.example deploy/env/accbuyer-db.env
cp deploy/env/accbuyer-api.env.example deploy/env/accbuyer-api.env
cd deploy
docker compose up --build
```

- API: http://localhost:8081  
- Front: http://localhost:3001  

## Функционал MVP

- Каталог товаров с **остатком на складе** (CRUD через API)
- Закупка (сбор): черновик → open → closed (списание со склада), удаление draft/cancelled
- **Корзина на несколько позиций** в рамках закупки
- Проверка: `доступно = склад − резерв в других открытых корзинах`

## Тесты и фаззинг

```bash
cd backend
go test ./...
go test -fuzz=FuzzAvailability -fuzztime=10s ./internal/stockcalc
go test -fuzz=FuzzValidateProductInput -fuzztime=10s ./internal/validate
```

Unit-тесты покрывают `validate`, `purchasestatus`, `stockcalc` и валидацию JSON-тел handlers.  
Fuzz-тесты (`func Fuzz*`) проверяют устойчивость парсинга и бизнес-правил на случайных входах.

Репозиторий: https://github.com/gl1n0m3c/AccBuyer
