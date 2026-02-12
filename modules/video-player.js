// Video Player Module - YouTube Integration

class VideoPlayer {
    constructor() {
        this.currentVideo = null;
        this.currentFilters = {
            exam: '',
            subject: '',
            difficulty: 'all',
            search: ''
        };
    }

    initialize() {
        console.log('[Videos] Initializing video player...');
        this.setupEventListeners();
        this.renderVideoLibrary();
    }

    setupEventListeners() {
        const examSelect = document.getElementById('videosExam');
        const subjectSelect = document.getElementById('videosSubject');
        const difficultySelect = document.getElementById('videosDifficulty');
        const searchInput = document.getElementById('videosSearch');

        if (examSelect) {
            examSelect.addEventListener('change', (e) => {
                this.currentFilters.exam = e.target.value;
                this.updateSubjects(e.target.value);
                this.renderVideoLibrary();
            });
        }

        if (subjectSelect) {
            subjectSelect.addEventListener('change', (e) => {
                this.currentFilters.subject = e.target.value;
                this.renderVideoLibrary();
            });
        }

        if (difficultySelect) {
            difficultySelect.addEventListener('change', (e) => {
                this.currentFilters.difficulty = e.target.value;
                this.renderVideoLibrary();
            });
        }

        if (searchInput) {
            // Debounce search
            let timeout;
            searchInput.addEventListener('input', (e) => {
                clearTimeout(timeout);
                timeout = setTimeout(() => {
                    this.currentFilters.search = e.target.value;
                    this.renderVideoLibrary();
                }, 300);
            });
        }
    }

    updateSubjects(examType) {
        const subjectSelect = document.getElementById('videosSubject');
        if (!subjectSelect) return;

        // Reset subjects
        subjectSelect.innerHTML = '<option value="">All Subjects</option>';

        if (!examType) return;

        // This would typically come from an API or shared constant
        // For now using the same mapping as other modules
        const subjects = {
            'upsc': ['History', 'Geography', 'Polity', 'Economy', 'Science & Tech', 'Environment'],
            'ssc': ['Reasoning', 'Quantitative Aptitude', 'English', 'General Awareness'],
            'banking': ['Reasoning', 'Quantitative Aptitude', 'English', 'Banking Awareness'],
            'railway': ['General Science', 'Mathematics', 'General Intelligence', 'General Awareness'],
            'state': ['History', 'Geography', 'Polity', 'Current Affairs'],
            'defense': ['Mathematics', 'General Ability', 'English']
        };

        const examSubjects = subjects[examType] || [];
        examSubjects.forEach(subject => {
            const option = document.createElement('option');
            option.value = subject.toLowerCase();
            option.textContent = subject;
            subjectSelect.appendChild(option);
        });
    }

    async renderVideoLibrary() {
        const container = document.getElementById('videosContent');
        if (!container) return;

        container.innerHTML = `
            <div style="text-align: center; padding: 2rem;">
                <div class="loading-spinner"></div>
                <p>Loading videos...</p>
            </div>
        `;

        try {
            const params = {};
            if (this.currentFilters.exam) {
                params.exam_type = this.currentFilters.exam;
            }
            if (this.currentFilters.subject) {
                params.subject = this.currentFilters.subject;
            }
            if (this.currentFilters.difficulty && this.currentFilters.difficulty !== 'all') {
                params.difficulty = this.currentFilters.difficulty;
            }
            if (this.currentFilters.search) {
                params.search = this.currentFilters.search;
            }

            console.log('[Videos] Fetching with params:', params);
            const response = await apiClient.get(API_CONFIG.ENDPOINTS.VIDEOS.LIST, params);
            console.log('[Videos] Response:', response);

            // Ensure videos is an array even if response is null/undefined
            let videos = Array.isArray(response) ? response : ((response && response.data) || []);

            // Final safety check
            if (!Array.isArray(videos)) {
                console.warn('[Videos] Expected array but got:', videos);
                videos = [];
            }

            if (videos.length === 0) {
                container.innerHTML = `
                    <div class="card" style="text-align: center; padding: var(--spacing-2xl);">
                    <h3>No videos found</h3>
                    <p style="color: var(--text-tertiary);">Try adjusting your filters or search terms.</p>
                    </div>
                `;
                return;
            }

            container.innerHTML = `
                <div class="grid grid-3">
                    ${videos.map(video => this.renderVideoCard(video)).join('')}
                </div>
            `;

        } catch (error) {
            console.error('[Videos] Failed to load:', error);
            container.innerHTML = `<div class="card error">Failed to load videos: ${error.message}</div>`;
        }
    }

    renderVideoCard(video) {
        const thumbnail = video.thumbnail_url || `https://img.youtube.com/vi/${video.youtube_video_id}/hqdefault.jpg`;

        return `
            <div class="card video-card" onclick="videoPlayer.playVideo('${video.youtube_video_id}', '${video.title.replace(/'/g, "\\'")}')">
                <div class="video-thumbnail">
                    <img src="${thumbnail}" alt="${video.title}" loading="lazy">
                    <div class="play-overlay">▶</div>
                    <span class="video-duration">${video.duration || '15:00'}</span>
                    ${video.is_premium ? '<span class="premium-badge">👑 Premium</span>' : ''}
                </div>
                <div class="video-info">
                    <div class="video-meta">
                        <span class="badge ${video.difficulty_level}">${video.difficulty_level}</span>
                        <span class="video-views">👁 ${video.view_count.toLocaleString()}</span>
                    </div>
                    <h3 class="video-title" title="${video.title}">${video.title}</h3>
                    <p class="video-description">${video.description ? video.description.substring(0, 80) + '...' : 'No description available'}</p>
                </div>
            </div>
        `;
    }

    playVideo(videoId, title) {
        // Determine if user can watch (premium check)
        // For now assuming all videos are accessible or handled by UI
        this.openVideoModal(videoId, title);
    }

    openVideoModal(videoId, title) {
        const modal = document.createElement('div');
        modal.className = 'modal active';
        modal.innerHTML = `
            <div class="modal-content video-modal">
                <div class="modal-header">
                    <h3>${title}</h3>
                    <button class="close-modal" onclick="this.closest('.modal').remove()">×</button>
                </div>
                <div class="video-container">
                    <iframe 
                        src="https://www.youtube.com/embed/${videoId}?autoplay=1" 
                        title="${title}"
                        frameborder="0" 
                        allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture" 
                        allowfullscreen>
                    </iframe>
                </div>
            </div>
        `;
        document.body.appendChild(modal);

        // Close on click outside
        modal.addEventListener('click', (e) => {
            if (e.target === modal) modal.remove();
        });
    }
}

// Initialize
var videoPlayer = new VideoPlayer();
window.videoPlayer = videoPlayer;
