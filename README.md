# XemTheThao - Sports Streaming Portal

A Go-based web application for sports streaming and information management.

## Project Setup & Deployment

### 1. VPS Timezone Configuration
Set the server timezone to Vietnam (Asia/Ho_Chi_Minh):
```bash
sudo timedatectl set-timezone Asia/Ho_Chi_Minh
```

### 2. Prerequisites
Ensure the following tools are installed on your VPS:
- **Git**: For version control and deployment.
- **Go**: Language runtime (version 1.18+ recommended).
- **Nginx**: Web server for reverse proxy.
- **Node.js & NPM**: Required to install and run PM2.
- **PM2**: Process manager to keep the app running.

### 3. Installation
1. Clone the repository:
   ```bash
   git clone <your-repository-url>
   cd XemTheThao
   ```
2. Configure environment variables:
   Copy `.env.example` to `.env` (if available) and update the values:
   ```bash
   nano .env
   ```
3. Build the application:
   ```bash
   go build -o app_xemthethao main.go
   ```

### 4. Process Management (PM2)
Start the application using PM2 to ensure it restarts automatically after crashes or reboots:
```bash
pm2 start ecosystem.config.js
```

### 5. Nginx Configuration
To point your domain/subdomain to the application (running on port 1253), create a new Nginx configuration file:

```bash
sudo nano /etc/nginx/sites-available/your.domain.com
```

Paste the following configuration (replace `your.domain.com` with your actual domain):

```nginx
server {
    listen 80;
    server_name your.domain.com;

    location / {
        # Proxy requests to the Go application running on port YOUR_PORT
        proxy_pass http://127.0.0.1:YOUR_PORT; 
        
        # Standard proxy headers
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_cache_bypass $http_upgrade;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

Enable the configuration and restart Nginx:
```bash
sudo ln -s /etc/nginx/sites-available/your.domain.com /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl restart nginx
```

## Environment Configuration
Update the `.env` file with your server details:
```env
SERVER_PORT=YOUR_PORT
SERVER_DOMAIN=http://your.domain.com/
```
