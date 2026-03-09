# PostgreSQL setup for Rapido backend

## Create the database (required first time)

If you see **"database rapido_db does not exist"**, create it:

**From terminal:**
```bash
psql -U postgres -h localhost -c "CREATE DATABASE rapido_db;"
```
(Use the same password as in your `.env` when prompted.)

**Or in your IDE (DataGrip, etc.):** connect to the default `postgres` database, then run:
```sql
CREATE DATABASE rapido_db;
```

Then start the backend again: `go run .` — the app will create the tables automatically.

---

## Fix: "password authentication failed for user postgres"

Your app is using the password from `backend/.env` (`DB_PASSWORD`). PostgreSQL is rejecting it, so you need to use the **actual** password for the `postgres` user on your machine.

### Option 1: Use the password you set when you installed PostgreSQL

1. Open `backend/.env`.
2. Set `DB_PASSWORD` to the password you use to connect to PostgreSQL (the one that works in psql or another client).

Example:
```env
DB_PASSWORD=your_actual_postgres_password
```

### Option 2: Set or reset the postgres user password

**If you installed PostgreSQL with Homebrew:**

```bash
# Connect (might need to allow your Mac user)
psql postgres

# In psql, set password for user postgres:
ALTER USER postgres PASSWORD 'postgres';
\q
```

Then keep `DB_PASSWORD=postgres` in `.env` (or use the new password you set).

**If you use Postgres.app:**  
It often creates a user with your Mac username and no password. Then in `.env` use:

```env
DB_USER=your_mac_username
DB_PASSWORD=
```

(Leave `DB_PASSWORD` empty only if your Postgres is configured to allow that.)

### Option 3: Create the database and user

```bash
psql postgres
```

In psql:

```sql
CREATE USER postgres WITH PASSWORD 'postgres';
CREATE DATABASE rapido_db OWNER postgres;
-- If user already exists, just set password:
ALTER USER postgres PASSWORD 'postgres';
\q
```

Then in `backend/.env`:

```env
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=rapido_db
```

---

After updating `.env`, run again:

```bash
cd backend
go run .
```
