# Create rapido_db in PgAdmin (same details as your connection)

Use the same server you already use (localhost:5432, user postgres).

## Steps

1. **Connect to your server**  
   In the left **Browser**, expand **Servers** → **PostgreSQL 16** → click your server (e.g. **mylocal**).  
   Make sure it’s connected (green icon or “Connected”).

2. **Create the database**  
   - Right‑click **Databases**.  
   - Choose **Create** → **Database…**.

3. **Database dialog – General tab**  
   - **Database:** `rapido_db`  
   - **Owner:** `postgres`  
   - Comment (optional): e.g. `Rapido app database`.

4. **Save**  
   Click **Save**.

5. **Check**  
   In the Browser, under **Databases** you should see **rapido_db**.

Your Go app’s `.env` should match this connection:

- **DB_HOST** = `localhost`
- **DB_PORT** = `5432`
- **DB_USER** = `postgres`
- **DB_PASSWORD** = (same password you use in PgAdmin for this server)
- **DB_NAME** = `rapido_db`

Then run: `go run .`
