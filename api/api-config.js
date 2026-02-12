// API Configuration
const API_CONFIG = {
    // Dynamically set BASE_URL based on the environment
    // Switch to your production domain when deploying (e.g., https://api.yourdomain.in)
    BASE_URL: (window.location.hostname === 'localhost' || window.location.hostname === '127.0.0.1' || window.location.hostname === '')
        ? 'http://localhost:8080/api/v1'
        : 'https://examprep-api.yourdomain.in/api/v1',
    TIMEOUT: 30000, // 30 seconds

    ENDPOINTS: {
        // Authentication
        AUTH: {
            SIGNUP: '/auth/signup',
            LOGIN: '/auth/login',
            PROFILE: '/auth/profile',
            LOGOUT: '/auth/logout'
        },

        // Exams & Subjects
        EXAMS: {
            LIST: '/exams',
            GET: (id) => `/exams/${id}`,
            SUBJECTS: (id) => `/exams/${id}/subjects`
        },

        // Questions
        QUESTIONS: {
            LIST: '/questions',
            GET: (id) => `/questions/${id}`,
            RANDOM: '/questions/random',
            STATS: '/questions/stats'
        },

        // Tests
        TESTS: {
            START: '/tests/start',
            LIST: '/tests',
            GET: (id) => `/tests/${id}`,
            SUBMIT: (id) => `/tests/${id}/submit`
        },

        // Study Materials
        MATERIALS: {
            LIST: '/materials',
            GET: (id) => `/materials/${id}`,
            STATS: '/materials/stats'
        },

        // Videos
        VIDEOS: {
            LIST: '/videos',
            GET: (id) => `/videos/${id}`,
            STATS: '/videos/stats'
        },

        // Syllabus
        SYLLABUS: {
            LIST: '/syllabus',
            GET: (id) => `/syllabus/${id}`
        },

        // Progress & Analytics
        PROGRESS: {
            DASHBOARD: '/progress/dashboard',
            SUBJECTS: '/progress/subjects',
            ACHIEVEMENTS: '/progress/achievements',
            STREAK: '/progress/streak'
        },

        // Mock Interview (AI)
        INTERVIEW: {
            CHAT: '/interview/chat'
        },

        // Subscription
        SUBSCRIPTION: {
            UPGRADE: '/subscription/upgrade'
        }
    }
};

// Export for use in other modules
window.API_CONFIG = API_CONFIG;
