// Authentication Service - Manages JWT tokens and auth state
class AuthService {
    constructor() {
        this.TOKEN_KEY = 'access_token';
        this.REFRESH_TOKEN_KEY = 'refresh_token';
        this.USER_KEY = 'current_user';
    }

    // Store authentication data
    setAuth(authData) {
        if (authData.access_token) {
            localStorage.setItem(this.TOKEN_KEY, authData.access_token);
        }
        if (authData.refresh_token) {
            localStorage.setItem(this.REFRESH_TOKEN_KEY, authData.refresh_token);
        }
        if (authData.user) {
            localStorage.setItem(this.USER_KEY, JSON.stringify(authData.user));
        }
    }

    // Get access token
    getToken() {
        return localStorage.getItem(this.TOKEN_KEY);
    }

    // Get refresh token
    getRefreshToken() {
        return localStorage.getItem(this.REFRESH_TOKEN_KEY);
    }

    // Get current user
    getUser() {
        const userStr = localStorage.getItem(this.USER_KEY);
        return userStr ? JSON.parse(userStr) : null;
    }

    // Check if user is authenticated
    isAuthenticated() {
        return !!this.getToken();
    }

    // Clear authentication data
    clearAuth() {
        localStorage.removeItem(this.TOKEN_KEY);
        localStorage.removeItem(this.REFRESH_TOKEN_KEY);
        localStorage.removeItem(this.USER_KEY);
    }

    // Get authorization header
    getAuthHeader() {
        const token = this.getToken();
        return token ? { 'Authorization': `Bearer ${token}` } : {};
    }
}

// Create singleton instance
var authService = new AuthService();
window.authService = authService;
