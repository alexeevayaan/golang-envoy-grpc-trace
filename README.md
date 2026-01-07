# 🚚 Shipment Service (pet project)

Реализованы **2 REST-ручки**:
- создание shipment
- получение shipment по `id`

Также подключён **Jaeger** для просмотра трейсов.

---

## 🚀 Запуск проекта

Поднять инфраструктуру:
make up

Применить миграции:
make migrate-up

Если миграции не установлены:
make migrate-install

---

## 🌐 Адреса

API: http://localhost:8080  
API prefix: /api/v1  
Jaeger UI: http://localhost:16686

---

## 📦 API

Создание shipment  
POST /api/v1/shipments

curl --location 'http://localhost:8080/api/v1/shipments' \
--header 'Content-Type: application/json' \
--data '{
"route": "Alamaty - Astana",
"price": 1245,
"customer": {
"idn": "111111111111"
}
}'

---

Получение shipment по ID  
GET /api/v1/shipments/{id}

curl --location 'http://localhost:8080/api/v1/shipments/9311ce53-5b0c-4e06-8ab2-c3e3380a8261'

---

## 🔎 Tracing

После запуска проекта можно открыть Jaeger UI и посмотреть трейсы запросов:
http://localhost:16686

