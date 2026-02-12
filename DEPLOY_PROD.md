# Production Deployment Guide 🚀

To make your application accessible to everyone across India, follow these steps to deploy your backend and frontend.

## 1. Backend Deployment (VPS)

You will need a Linux server (Virtual Private Server). We recommend using **AWS (Mumbai)**, **Google Cloud (Delhi)**, or **DigitalOcean** for the best performance in India.

### Prerequisites
- Install **Docker** and **Docker Compose** on your server.
- A **Domain Name** (e.g., `api.yourdomain.in`).

### Steps
1. **Transfer Files**: Copy the `backend` directory to your server.
2. **Configure Environment**:
   Create a `.env` file in the server's `backend` directory:
   ```env
   APP_ENV=production
   DB_DRIVER=postgres
   DB_HOST=db
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=your_secure_password
   DB_NAME=examprep
   DB_SSLMODE=disable
   JWT_SECRET=your_secure_random_secret
   GEMINI_API_KEY=your_gemini_api_key
   CORS_ALLOWED_ORIGINS=https://your-frontend-domain.vercel.app
   ```
3. **Run with Docker**:
   ```bash
   docker-compose -f docker-compose.prod.yml up -d --build
   ```
4. **Setup SSL & Reverse Proxy**:
   Use **Nginx** and **Certbot** to point your domain to the backend:
   ```bash
   # Example Nginx Config
   server {
       server_name api.yourdomain.in;
       location / {
           proxy_pass http://localhost:8080;
       }
   }
   ```

## 2. Frontend Deployment (Vercel)

Vercel is free and provides a global Content Delivery Network (CDN), making your site fast in every state of India.

1. **GitHub**: Push your code to a GitHub repository.
2. **Vercel Connect**:
   - Go to [Vercel](https://vercel.com) and click **"Add New Project"**.
   - Import your GitHub repository.
3. **Configure**:
   - **Framework Preset**: Other (Vanilla JS).
   - **Root Directory**: `./` (or wherever your `index.html` is).
   - **Output Directory**: `.`
4. **Update API Config**:
   Before deploying, ensure `api/api-config.js` is updated with your backend domain:
   ```javascript
   // In api/api-config.js
   BASE_URL: 'https://api.yourdomain.in/api/v1'
   ```
5. **Deploy**: Click "Deploy". Vercel will give you a link like `your-project.vercel.app`.

---

## Need Help?
If you get stuck during the server setup, follow these tips:
- **Latency**: Choose a server location in **Mumbai** or **Delhi**.
- **Security**: Never share your `.env` file or `JWT_SECRET`.
- **Database**: Ensure you have regular backups of the `postgres_data` volume.
