# E-Wallet Service

## Highlights

- This wallet application is built using **Go 1.25** and **PostgreSQL 18**.
- API test results can be found in the **test-result** directory.
- The application supports:
  - Wallet creation
  - Wallet top-up
  - Wallet payment
  - Wallet-to-wallet transfer (close-loop)
  - Wallet suspension
  - Wallet information inquiry

---

> **Note**
>
> The database backup already contains sample data used in the test scenarios below. Please restore the database before executing the API tests. The wallet IDs, transaction IDs, and balances referenced in the examples are expected to exist after restoring the provided database backup.

## Design Considerations 

This project was developed with the following considerations:

- Transaction consistency using database transactions.
- Duplicate transaction prevention through unique transaction identifiers.
- Validation of wallet status before financial operations.
- Balance validation to prevent negative wallet balances.
- Separation between wallet balance and transaction ledger records.
- RESTful API design with appropriate HTTP status codes.


## How to Run

### 1. Restore Database

Restore the database backup included in this repository:

```text
voca_wallet_2026_06_15_backup.sql
```

Example:

```bash
psql -U postgres -d voca_wallet < voca_wallet_2026_06_15_backup.sql
```

---

### 2. Run the Application

The application binary is already provided:

```text
voca-wallet.exe
```

Run it directly:

```bash
voca-wallet.exe
```

---

### 3. Build from Source (Optional)

If the executable file is not available, build it manually from the project root directory.

Build:

```bash
go build -o voca-wallet
```

Run:

```bash
./voca-wallet
```

or

```bash
go run .
```

---

### 4. Verify Application

The application will start on:

```text
http://localhost:8080
```

---

### 5. Execute Test Scenarios

Please use the cURL examples provided in the **API Test Scenarios** section below to verify the functionality.

---

# API Test Scenarios

## Base URL

```text
http://localhost:8080
```

---

# 1. Create Wallet

**Endpoint**

```http
POST /wallets
```

## Positive Case - Create Wallet Successfully

### Request

```bash
curl --location --request POST 'http://localhost:8080/wallets' \
--data '{
  "owner_id": "VG-0000004",
  "currency": "IDR"
}'
```

### Expected Response

**HTTP 200**

```json
{
  "status": true,
  "message": "successful",
  "data": {
    "wallet_id": "WAL-IDR-20260615211615243",
    "owner_id": "VG-0000004",
    "currency": "IDR",
    "created_at": "2026-06-15T21:16:20.245+07:00"
  }
}
```

## Negative Case - Duplicate Owner Currency

**HTTP 409**

```json
{
  "status": false,
  "message": "duplicate currency",
  "data": {
    "wallet_id": "",
    "owner_id": "",
    "currency": "",
    "created_at": ""
  }
}
```

## Negative Case - Invalid Request

Request:

```json
{
  "owner_id": "",
  "currency": ""
}
```

**HTTP 400**

```json
{
  "status": false,
  "message": "invalid request",
  "data": {
    "wallet_id": "",
    "owner_id": "",
    "currency": "",
    "created_at": ""
  }
}
```

---

# 2. Top Up Wallet

**Endpoint**

```http
POST /wallets/{wallet_id}/topup
```

## Positive Case

```bash
curl --location --request POST \
'http://localhost:8080/wallets/WAL-IDR-20260615211615243/topup' \
--data '{
  "transaction_id": "DEPO-20260615-0000005",
  "amount": 1500000.00
}'
```

**HTTP 200**

```json
{
  "status": true,
  "message": "successful",
  "data": {
    "wallet_id": "WAL-IDR-20260615211615243",
    "transaction_id": "DEPO-20260615-0000005",
    "balance": "1500000"
  }
}
```

### Negative Cases

| Scenario | HTTP Status |
|-----------|------------|
| Duplicate transaction ID | 409 |
| Amount must be greater than zero | 400 |
| Invalid request | 400 |
| Wallet suspended | 403 |

---

# 3. Payment via Wallet

**Endpoint**

```http
POST /wallets/{wallet_id}/pay
```

## Positive Case

```bash
curl --location --request POST \
'http://localhost:8080/wallets/WAL-IDR-20260615211615243/pay' \
--data '{
  "transaction_id": "PAY-PUBG-20260615-A004",
  "description": "PUBG Credit",
  "amount": 112000.00
}'
```

**HTTP 200**

```json
{
  "status": true,
  "message": "successful",
  "data": {
    "wallet_id": "WAL-IDR-20260615211615243",
    "transaction_id": "PAY-PUBG-20260615-A004",
    "amount": "112000",
    "latest_balance": "1388000"
  }
}
```

### Negative Cases

| Scenario | HTTP Status |
|-----------|------------|
| Duplicate transaction ID | 409 |
| Amount must be greater than zero | 400 |
| Invalid request | 400 |
| Wallet suspended | 403 |
| Insufficient balance | 403 |

---

# 4. Transfer Balance (Close Loop)

**Endpoint**

```http
POST /wallets/transfer
```

## Positive Case

```bash
curl --location --request POST \
'http://localhost:8080/wallets/transfer' \
--data '{
  "from_wallet_id": "WAL-IDR-20260615211615243",
  "to_wallet_id": "WAL-IDR-20260615194614194",
  "transaction_id": "TRF-VGWAL-20260615-T004",
  "description": "Transfer balance",
  "amount": 100000.00
}'
```

**HTTP 200**

```json
{
  "status": true,
  "message": "successful",
  "data": {
    "from_wallet_id": "WAL-IDR-20260615211615243",
    "to_wallet_id": "WAL-IDR-20260615194614194",
    "transaction_id": "TRF-VGWAL-20260615-T004",
    "latest_balance": "1288000"
  }
}
```

### Negative Cases

| Scenario | HTTP Status |
|-----------|------------|
| Invalid destination currency | 400 |
| Amount must be greater than zero | 400 |
| Invalid request | 400 |
| Wallet suspended | 403 |
| Insufficient balance | 403 |

---

# 5. Suspend Wallet

**Endpoint**

```http
POST /wallets/{wallet_id}/suspend
```

## Positive Case

```bash
curl --location --request POST \
'http://localhost:8080/wallets/WAL-IDR-20260615205841642/suspend'
```

**HTTP 200**

```json
{
  "status": true,
  "message": "successful",
  "data": {
    "wallet_id": "WAL-IDR-20260615205841642",
    "suspended_at": "2026-06-15T22:02:49.028+07:00"
  }
}
```

### Negative Case

| Scenario | HTTP Status |
|-----------|------------|
| Wallet not found | 404 |

---

# 6. Wallet Information

**Endpoint**

```http
GET /wallets/{wallet_id}
```

## Positive Case

```bash
curl --location --request GET \
'http://localhost:8080/wallets/WAL-IDR-20260615205841642'
```

**HTTP 200**

```json
{
  "status": true,
  "message": "successful",
  "data": {
    "wallet_id": "WAL-IDR-20260615183306271",
    "currency": "IDR",
    "status": "ACTIVE",
    "balance": "1527000"
  }
}
```

### Negative Case

| Scenario | HTTP Status |
|-----------|------------|
| Wallet not found | 404 |

---

# Test Coverage Summary

| Flow | Positive | Negative |
|--------|----------|----------|
| Create Wallet | ✅ | ✅ |
| Top Up Wallet | ✅ | ✅ |
| Payment via Wallet | ✅ | ✅ |
| Transfer Balance | ✅ | ✅ |
| Suspend Wallet | ✅ | ✅ |
| Wallet Information | ✅ | ✅ |

Total scenarios covered: **24 test cases**