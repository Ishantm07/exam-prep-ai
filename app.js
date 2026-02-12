// Main Application Logic

class App {
    constructor() {
        this.currentPage = 'dashboard';
        this.theme = localStorage.getItem('theme') || 'light';
    }

    init() {
        this.setupTheme();

        // Initialize Auth First
        if (typeof authManager !== 'undefined') {
            authManager.initialize();
        }

        this.setupNavigation();
        this.setupMobileMenu();
        this.setupTestPage();
        this.setupInterviewPage();
        this.setupSyllabusPage();
        this.setupMaterialsPage();
        this.setupVideosPage();
        profileManager.initialize();
        this.updateDashboard();
        // progressTracker.updateStudyStreak(); // Method doesn't exist, causing TypeError
    }

    setupTheme() {
        document.documentElement.setAttribute('data-theme', this.theme);
        const themeToggle = document.getElementById('themeToggle');
        themeToggle.textContent = this.theme === 'dark' ? '☀️' : '🌙';

        themeToggle.addEventListener('click', () => {
            this.theme = this.theme === 'light' ? 'dark' : 'light';
            document.documentElement.setAttribute('data-theme', this.theme);
            themeToggle.textContent = this.theme === 'dark' ? '☀️' : '🌙';
            localStorage.setItem('theme', this.theme);
        });
    }

    setupNavigation() {
        const navButtons = document.querySelectorAll('.nav-btn');

        navButtons.forEach(btn => {
            btn.addEventListener('click', () => {
                const page = btn.dataset.page;
                this.navigateToPage(page);

                // Close mobile menu if open
                const nav = document.getElementById('mainNav');
                if (nav.classList.contains('mobile-open')) {
                    nav.classList.remove('mobile-open');
                }
            });
        });

        // Quick action buttons
        const quickActionButtons = document.querySelectorAll('[data-page]');
        quickActionButtons.forEach(btn => {
            if (!btn.classList.contains('nav-btn')) {
                btn.addEventListener('click', () => {
                    const page = btn.dataset.page;
                    this.navigateToPage(page);
                });
            }
        });
    }

    setupMobileMenu() {
        const mobileMenuToggle = document.getElementById('mobileMenuToggle');
        const mainNav = document.getElementById('mainNav');

        if (mobileMenuToggle && mainNav) {
            mobileMenuToggle.addEventListener('click', () => {
                mainNav.classList.toggle('mobile-open');
            });

            // Close on click outside
            document.addEventListener('click', (e) => {
                if (!e.target.closest('.header') && mainNav.classList.contains('mobile-open')) {
                    mainNav.classList.remove('mobile-open');
                }
            });
        }
    }

    navigateToPage(page) {
        // Hide all pages
        document.querySelectorAll('.page').forEach(p => {
            p.classList.remove('active');
        });

        // Show selected page
        document.getElementById(page).classList.add('active');

        // Update nav buttons
        document.querySelectorAll('.nav-btn').forEach(btn => {
            btn.classList.remove('active');
            if (btn.dataset.page === page) {
                btn.classList.add('active');
            }
        });

        this.currentPage = page;

        // Page-specific initialization
        if (page === 'progress') {
            window.progressTracker.renderProgressPage();
        } else if (page === 'materials') {
            // Re-render materials to ensure content is visible
            if (window.studyMaterialsManager) {
                window.studyMaterialsManager.renderMaterials();
            }
        } else if (page === 'videos') {
            this.setupVideosPage();
        }
    }

    updateDashboard() {
        window.progressTracker.updateDashboard();
    }

    setupTestPage() {
        const examCategory = document.getElementById('examCategory');
        const testSubject = document.getElementById('testSubject');
        const startTestBtn = document.getElementById('startTestBtn');

        examCategory.addEventListener('change', (e) => {
            const category = e.target.value;
            this.updateTestSubjects(category);
        });

        startTestBtn.addEventListener('click', () => {
            const category = examCategory.value;
            const subjectId = testSubject.value;
            const difficulty = document.getElementById('testDifficulty').value;
            const questionCount = document.getElementById('testQuestions').value;

            if (!category || !subjectId) {
                alert('Please select both exam category and subject');
                return;
            }

            const subjectName = testSubject.options[testSubject.selectedIndex].text.split(' (')[0];

            testEngine.startTest({
                examType: category,
                examName: category.toUpperCase(), // Fallback name
                subject: parseInt(subjectId), // Use ID directly
                subjectName: subjectName,
                difficulty: difficulty,
                questionCount: questionCount
            });
        });
    }

    async updateTestSubjects(examType) {
        const testSubject = document.getElementById('testSubject');

        if (!examType) {
            testSubject.innerHTML = '<option value="">First select exam category</option>';
            return;
        }

        try {
            // Show loading state
            testSubject.innerHTML = '<option value="">Loading subjects...</option>';
            testSubject.disabled = true;

            // Fetch question statistics from API to get subject list
            const url = API_CONFIG.BASE_URL + API_CONFIG.ENDPOINTS.QUESTIONS.STATS;
            console.log('Fetching subjects from:', url);
            const response = await apiClient.get(API_CONFIG.ENDPOINTS.QUESTIONS.STATS, {
                exam_type: examType
            });

            const stats = response.data || [];

            if (stats.length === 0) {
                testSubject.innerHTML = '<option value="">No subjects available</option>';
                testSubject.disabled = false;
                return;
            }

            // Build subject options using ID as value
            testSubject.innerHTML = `
                <option value="">Choose subject...</option>
                ${stats.map(s => `
                    <option value="${s.subject_id}">${s.subject} (${s.total} questions)</option>
                `).join('')}
            `;
            testSubject.disabled = false;

        } catch (error) {
            console.error('Failed to load subjects:', error);
            testSubject.innerHTML = '<option value="">Failed to load subjects</option>';
            testSubject.disabled = false;
        }
    }

    setupInterviewPage() {
        console.log('[App] Setting up Interview Page...');
        const startInterviewBtn = document.getElementById('startInterviewBtn');

        if (!startInterviewBtn) {
            console.error('[App] Start Interview button not found!');
            return;
        }

        // Remove existing listeners to avoid duplicates (clone node trick)
        const newBtn = startInterviewBtn.cloneNode(true);
        startInterviewBtn.parentNode.replaceChild(newBtn, startInterviewBtn);

        newBtn.addEventListener('click', () => {
            console.log('[App] Start Interview clicked');
            const type = document.getElementById('interviewType').value;
            const duration = parseInt(document.getElementById('interviewDuration').value);

            console.log(`[App] Starting interview: ${type}, ${duration} mins`);

            if (window.aiInterview) {
                window.aiInterview.startInterview({
                    type: type,
                    duration: duration
                });
            } else {
                console.error('[App] aiInterview module not loaded!');
                alert('Error: AI Interview module not loaded. Please refresh.');
            }
        });
    }

    setupSyllabusPage() {
        syllabusManager.initialize();
    }

    setupMaterialsPage() {
        studyMaterialsManager.initialize();
    }

    setupVideosPage() {
        if (window.videoPlayer) {
            videoPlayer.initialize();
        }
    }
}

// Initialize app when DOM is loaded
document.addEventListener('DOMContentLoaded', () => {
    window.app = new App();
    window.app.init();
});
