// Authentication Manager - Handles Login, Signup, and Session Management
class AuthManager {
    constructor() {
        this.currentUser = null;
    }

    async initialize() {
        console.log('[Auth] Initializing...');

        // Check if user is already logged in via AuthService
        if (authService.isAuthenticated()) {
            this.currentUser = authService.getUser();
            console.log('[Auth] User is logged in:', this.currentUser?.email);

            // Validate session with profile endpoint
            try {
                const profile = await apiClient.get(API_CONFIG.ENDPOINTS.AUTH.PROFILE);
                // Update user data if needed
                const currentAuth = {
                    access_token: authService.getToken(),
                    refresh_token: authService.getRefreshToken(),
                    user: profile.data
                };
                authService.setAuth(currentAuth);
                this.currentUser = profile.data;
            } catch (error) {
                console.warn('[Auth] Session validation failed:', error);
                // If profile fetch fails, the session is likely invalid. Clear it.
                this.currentUser = null;
                authService.clearAuth();
            }
        }

        this.checkAuthStatus();
        this.setupEventListeners();
    }

    checkAuthStatus() {
        if (this.currentUser) {
            console.log('[Auth] Showing main app');
            this.showApp();
        } else {
            console.log('[Auth] Showing login');
            this.showAuth();
        }
    }

    showApp() {
        const authContainer = document.getElementById('authContainer');
        const header = document.querySelector('.header');
        const main = document.querySelector('.main');

        if (authContainer) authContainer.style.display = 'none';
        if (header) header.style.display = 'block';
        if (main) main.style.display = 'block';

        // Load user profile data
        if (window.profileManager) {
            profileManager.loadProfile();
        }

        // Explicitly navigate to dashboard to ensure content is visible
        if (window.app && typeof window.app.navigateToPage === 'function') {
            window.app.navigateToPage('dashboard');
        }
    }

    showAuth() {
        const authContainer = document.getElementById('authContainer');
        const header = document.querySelector('.header');
        const main = document.querySelector('.main');

        if (authContainer) authContainer.style.display = 'flex';
        if (header) header.style.display = 'none';
        if (main) main.style.display = 'none';

        this.switchView('login');
    }

    setupEventListeners() {
        // Switch Views
        document.querySelectorAll('.auth-switch-btn').forEach(btn => {
            btn.addEventListener('click', (e) => {
                e.preventDefault();
                const target = e.target.dataset.target;
                if (target) this.switchView(target);
            });
        });

        // Login Form
        const loginForm = document.getElementById('loginForm');
        if (loginForm) {
            loginForm.addEventListener('submit', (e) => {
                e.preventDefault();
                this.handleLogin();
            });
        }

        // Signup Form
        const signupForm = document.getElementById('signupForm');
        if (signupForm) {
            signupForm.addEventListener('submit', (e) => {
                e.preventDefault();
                this.handleSignup();
            });
        }

        // Forgot Password Form
        const forgotForm = document.getElementById('forgotForm');
        if (forgotForm) {
            forgotForm.addEventListener('submit', (e) => {
                e.preventDefault();
                this.handleForgot();
            });
        }
        // Global Auth Logout Listener
        window.addEventListener('auth:logout', () => {
            console.log('[Auth] Received logout signal');
            // Check if we are already in auth view to avoid loops
            const authContainer = document.getElementById('authContainer');
            if (authContainer && authContainer.style.display !== 'flex') {
                this.logout();
            }
        });
    }

    switchView(viewName) {
        document.querySelectorAll('.auth-view').forEach(el => el.style.display = 'none');
        const targetView = document.getElementById(`${viewName}View`);
        if (targetView) targetView.style.display = 'block';
    }

    async handleSignup() {
        const nameInput = document.getElementById('signupName');
        const emailInput = document.getElementById('signupEmail');
        const passwordInput = document.getElementById('signupPassword');
        const goalInput = document.getElementById('signupGoal');
        const submitBtn = document.querySelector('#signupForm button[type="submit"]');

        const name = nameInput.value.trim();
        const email = emailInput.value.trim();
        const password = passwordInput.value;
        const goal = goalInput.value;

        if (!name || !email || !password) {
            apiClient.showError('Please fill in all fields');
            return;
        }

        try {
            apiClient.showLoading(submitBtn);

            const response = await apiClient.post(API_CONFIG.ENDPOINTS.AUTH.SIGNUP, {
                email: email,
                password: password,
                full_name: name,
                target_exam: goal
            });

            apiClient.showSuccess('Account created successfully!');

            // Auto login with the returned data
            this.loginUser(response.data);

        } catch (error) {
            console.error('[Auth] Signup failed:', error);
            apiClient.showError(error.message || 'Signup failed. Please try again.');
        } finally {
            apiClient.hideLoading(submitBtn);
        }
    }

    async handleLogin() {
        const emailInput = document.getElementById('loginEmail');
        const passwordInput = document.getElementById('loginPassword');
        const submitBtn = document.querySelector('#loginForm button[type="submit"]');

        const email = emailInput.value.trim();
        const password = passwordInput.value;

        if (!email || !password) {
            apiClient.showError('Please enter email and password');
            return;
        }

        try {
            apiClient.showLoading(submitBtn);

            const response = await apiClient.post(API_CONFIG.ENDPOINTS.AUTH.LOGIN, {
                email: email,
                password: password
            });

            this.loginUser(response.data);

        } catch (error) {
            console.error('[Auth] Login failed:', error);
            apiClient.showError(error.message || 'Invalid email or password');
        } finally {
            apiClient.hideLoading(submitBtn);
        }
    }

    handleForgot() {
        const email = document.getElementById('forgotEmail').value.trim();
        if (email) {
            apiClient.showSuccess(`Password reset link sent to ${email} (Simulated)`);
            this.switchView('login');
        } else {
            apiClient.showError('Please enter your email address');
        }
    }

    loginUser(authData) {
        // Store auth data via service
        authService.setAuth(authData);
        this.currentUser = authData.user;

        // Show success and redirect
        apiClient.showSuccess(`Welcome back, ${this.currentUser.full_name || 'User'}!`);
        this.showApp();
    }

    async logout() {
        try {
            // Attempt server-side logout (optional, best effort)
            await apiClient.post(API_CONFIG.ENDPOINTS.AUTH.LOGOUT);
        } catch (e) {
            console.warn('[Auth] Server logout failed:', e);
        } finally {
            console.log('[Auth] Logging out');
            authService.clearAuth();
            this.currentUser = null;
            this.showAuth();
            apiClient.showSuccess('Logged out successfully');
        }
    }

    isPremium() {
        return this.currentUser && this.currentUser.is_premium === true;
    }
}

const authManager = new AuthManager();
window.authManager = authManager;
