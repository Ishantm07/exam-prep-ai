# PostgreSQL Installation Guide for Windows

## Installation Failed via winget

The automated installation via winget encountered a download error (403 Forbidden). 

## Alternative Installation Methods

### Method 1: Official PostgreSQL Installer (Recommended)

1. **Download the installer:**
   - Visit: https://www.postgresql.org/download/windows/
   - Or direct link: https://www.enterprisedb.com/downloads/postgres-postgresql-downloads
   - Download PostgreSQL 16.x for Windows x64

2. **Run the installer:**
   - Double-click the downloaded `.exe` file
   - Follow the installation wizard

3. **Installation Settings:**
   ```
   Installation Directory: C:\Program Files\PostgreSQL\16
   Components to install:
   ✓ PostgreSQL Server
   ✓ pgAdmin 4 (GUI tool)
   ✓ Stack Builder (optional)
   ✓ Command Line Tools
   
   Data Directory: C:\Program Files\PostgreSQL\16\data
   
   Password: [Choose a strong password for 'postgres' user]
   Port: 5432 (default)
   Locale: Default locale
   ```

4. **Important Notes:**
   - **Remember the password** you set for the `postgres` superuser
   - Keep the default port `5432` unless you have a conflict
   - The installer will create a Windows service that auto-starts

### Method 2: Using Chocolatey

If you have Chocolatey installed:

```powershell
choco install postgresql16
```

### Method 3: Docker (For Development)

If you have Docker Desktop installed:

```powershell
# Pull PostgreSQL image
docker pull postgres:16

# Run PostgreSQL container
docker run --name examprep-postgres `
  -e POSTGRES_PASSWORD=your_password `
  -e POSTGRES_DB=examprep_ai `
  -p 5432:5432 `
  -d postgres:16
```

## Post-Installation Steps

### 1. Verify Installation

Open PowerShell and run:

```powershell
# Check PostgreSQL version
psql --version

# If psql is not in PATH, add it:
# C:\Program Files\PostgreSQL\16\bin
```

### 2. Add PostgreSQL to PATH

```powershell
# Add to system PATH (run as Administrator)
$env:Path += ";C:\Program Files\PostgreSQL\16\bin"

# Make it permanent
[Environment]::SetEnvironmentVariable(
    "Path",
    [Environment]::GetEnvironmentVariable("Path", "Machine") + ";C:\Program Files\PostgreSQL\16\bin",
    "Machine"
)
```

### 3. Test Connection

```powershell
# Connect to PostgreSQL
psql -U postgres

# You'll be prompted for the password you set during installation
```

### 4. Create ExamPrep Database

```sql
-- In psql prompt
CREATE DATABASE examprep_ai;

-- List databases
\l

-- Connect to the database
\c examprep_ai

-- Quit
\q
```

### 5. Run the Schema

Once connected, run our schema file:

```powershell
# From project directory
psql -U postgres -d examprep_ai -f database/schema.sql
```

## GUI Tools

### pgAdmin 4 (Installed with PostgreSQL)

1. Open pgAdmin 4 from Start Menu
2. Create a new server connection:
   - Name: ExamPrep Local
   - Host: localhost
   - Port: 5432
   - Username: postgres
   - Password: [your password]
   - Database: examprep_ai

### Alternative GUI Tools

- **DBeaver** (Free, multi-database): https://dbeaver.io/
- **TablePlus** (Premium): https://tableplus.com/
- **DataGrip** (JetBrains, Premium): https://www.jetbrains.com/datagrip/

## Environment Variables for Application

Create a `.env` file in your project root:

```env
# Database Configuration
DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_NAME=examprep_ai
DATABASE_USER=postgres
DATABASE_PASSWORD=your_password_here

# Connection Pool
DATABASE_POOL_MIN=2
DATABASE_POOL_MAX=10

# Connection URL (for ORMs like Prisma, TypeORM)
DATABASE_URL=postgresql://postgres:your_password_here@localhost:5432/examprep_ai
```

## Troubleshooting

### Port 5432 Already in Use

```powershell
# Check what's using port 5432
netstat -ano | findstr :5432

# Kill the process (replace PID)
taskkill /PID <process_id> /F
```

### Service Not Starting

```powershell
# Check service status
Get-Service postgresql-x64-16

# Start service
Start-Service postgresql-x64-16

# Restart service
Restart-Service postgresql-x64-16
```

### Cannot Connect

1. Check if service is running
2. Verify firewall settings
3. Check `pg_hba.conf` file:
   - Location: `C:\Program Files\PostgreSQL\16\data\pg_hba.conf`
   - Ensure local connections are allowed

### Reset postgres Password

```powershell
# Edit pg_hba.conf
# Change: local all postgres md5
# To:     local all postgres trust

# Restart service
Restart-Service postgresql-x64-16

# Connect without password
psql -U postgres

# Change password
ALTER USER postgres PASSWORD 'new_password';

# Revert pg_hba.conf changes
# Restart service again
```

## Next Steps

After successful installation:

1. ✅ Install PostgreSQL
2. ✅ Create `examprep_ai` database
3. ✅ Run `database/schema.sql`
4. 📝 Create seed data (`database/seeds.sql`)
5. 🔧 Set up backend API (Node.js/Express or Python/Flask)
6. 🔐 Implement authentication
7. 📊 Migrate localStorage data

## Useful Commands

```powershell
# Connect to database
psql -U postgres -d examprep_ai

# Run SQL file
psql -U postgres -d examprep_ai -f script.sql

# Backup database
pg_dump -U postgres examprep_ai > backup.sql

# Restore database
psql -U postgres -d examprep_ai < backup.sql

# List all databases
psql -U postgres -c "\l"

# List all tables in database
psql -U postgres -d examprep_ai -c "\dt"
```

## Resources

- **Official Documentation**: https://www.postgresql.org/docs/16/
- **Tutorial**: https://www.postgresqltutorial.com/
- **pgAdmin Docs**: https://www.pgadmin.org/docs/
- **PostgreSQL Exercises**: https://pgexercises.com/

---

**Note:** Please download and install PostgreSQL manually from the official website, then return here to continue with database setup.
