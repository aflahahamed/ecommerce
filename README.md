# Ecommerce API

This Go backend uses Gin and MongoDB. It requires Go 1.21 or later and MongoDB 5.0 or later.

## Run locally

```sh
docker compose up -d
export SECRET_KEY="$(openssl rand -hex 32)"
go run .
```

The API listens on port 8000. Set `PORT` or `MONGODB_URI` to override the local defaults. Keep the same signing key across restarts to preserve existing sessions. Startup creates unique indexes for email and phone. Resolve duplicate values in existing user records before starting.

## Authentication

Sign up and log in at `http://localhost:8000`.

```sh
curl -X POST http://localhost:8000/users/signup -H 'Content-Type: application/json' \
  -d '{"first_name":"Aflah","last_name":"Ahamed","email":"aflah@test.com","password":"aflahaflah","phone":"+91740654657"}'

curl -X POST http://localhost:8000/users/login -H 'Content-Type: application/json' \
  -d '{"email":"aflah@test.com","password":"aflahaflah"}'
```

Signup returns a `user_id`. Login returns the ID and a signed access token valid for 24 hours. Log in again after expiry or after upgrading from the previous token format.

All other routes require `Authorization: Bearer <token>`. The legacy `token` header also works. Missing or invalid tokens return 401. The API uses the token owner for cart, address and order operations and ignores client-supplied user IDs.

To enable product creation, set `ADMIN_USER_ID` to the chosen account's `user_id` and restart the server. Other accounts receive 403.

```sh
curl http://localhost:8000/users/productview -H "Authorization: Bearer $TOKEN"
```

## Protected endpoints

| Method | Path | Input |
| --- | --- | --- |
| POST | /admin/addproduct | Product JSON |
| GET | /users/productview | Lists products |
| GET | /users/search?name=asus | Case-insensitive substring |
| GET | /addtocart?id=PRODUCT_ID | Product ID |
| GET | /removeitem?id=PRODUCT_ID | Product ID |
| POST | /addaddress | Address JSON, home first and work second |
| PUT | /edithomeaddress | Address JSON |
| PUT | /editworkaddress | Address JSON |
| GET | /deleteaddresses | Clears both addresses |
| GET | /cartcheckout | Orders and clears the cart |
| GET | /instantbuy?id=PRODUCT_ID | Orders one product |

Use the returned `Product_ID` for cart and purchase requests.

Product JSON

```json
{"product_name":"ASUS laptop","price":50000,"rating":7,"image":"asus.png"}
```

Address JSON

```json
{"house_name":"Black house","street_name":"8th cross street","city_name":"Mangalore","pin_code":"54564186"}
```

Run `go test ./...` to check route authentication without MongoDB.
