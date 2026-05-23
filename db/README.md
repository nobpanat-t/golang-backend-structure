### 📄 คำสั่งการใช้งาน database script migration 
#### 🛠️ Development
```bash
./migrate.sh dev
```
---
#### 🏗 Staging
```bash
./migrate.sh staging
```
---
#### 🧪 Test
```bash
./migrate.sh test
```
---
#### 🚀 Production
```bash
./migrate.sh prod
```
---
---

### 💾 Database schema
```txt

```
---

### flyway migrate script template
```
#!/bin/bash

DB_USER=
DB_PASS=
DB_HOST=
DB_PORT=

ENV=$1

case $ENV in
  dev)     DB_NAME="nongma_connect_dev" ;;
  staging) DB_NAME="nongma_connect_staging" ;;
  test)    DB_NAME="nongma_connect_test" ;;
  prod)    DB_NAME="nongma_connect" ;;
  *)
    echo "❌ Usage: ./migrate.sh [dev|staging|test|prod]"
    exit 1
    ;;
esac

echo "🚀 Running Flyway on $ENV..."

flyway migrate \
  -url="jdbc:postgresql://$DB_HOST:$DB_PORT/$DB_NAME" \
  -user="$DB_USER" \
  -password="$DB_PASS" \
  -locations="filesystem:migration"

```