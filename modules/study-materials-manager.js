/**
 * StudyMaterialsManager v3.0 - Robust Implementation
 * Features:
 * - Explicit State Logging
 * - Graceful Error Handling (No Blank Screens)
 * - Auto-Authentication Check
 * - Cache Buster: v=debug4
 */

class StudyMaterialsManager {
  constructor() {
    this.state = {
      loading: false,
      error: null,
      filters: {
        exam: '',
        subject: '',
        difficulty: 'all',
        search: ''
      },
      materials: []
    };
    console.log('[Materials v3] Initialized');
  }

  // Called by app.js
  initialize() {
    console.log('[Materials v3] initialize() called');
    this.setupUI();
    this.attachEventListeners();

    // Initial Load
    this.loadExams().then(() => {
      // Only load materials after exams might be helpful, but not strictly required
      // We do it in parallel or dependent?
      // Let's just fire it.
    });

    if (this.checkAuth()) {
      this.loadMaterials();
    } else {
      this.showLoginPrompt();
    }
  }

  // Compatibility Alias
  renderMaterials() {
    console.log('[Materials v3] renderMaterials() alias called');
    this.initialize();
  }

  checkAuth() {
    if (window.authManager && window.authManager.currentUser) {
      return true;
    }
    console.warn('[Materials v3] User not authenticated');
    return false;
  }

  setupUI() {
    // 1. Show Filters (Un-hide them if hidden by maintenance mode)
    const materialsSection = document.getElementById('materials');
    if (materialsSection) {
      const card = materialsSection.querySelector('.card');
      if (card) wrapper: {
        card.style.display = 'block'; // Show filters
      }
    }

    // 2. Set Container to Loading
    this.renderLoading();
  }

  attachEventListeners() {
    // Use event delegation or direct attach if elements exist
    const safeAttach = (id, event, handler) => {
      const el = document.getElementById(id);
      if (el) {
        el.removeEventListener(event, handler); // Clean up old
        el.addEventListener(event, handler);
      }
    };

    // Exam Filter
    safeAttach('materialsExam', 'change', (e) => {
      this.state.filters.exam = e.target.value;
      this.state.filters.subject = ''; // Reset subject
      this.updateSubjectOptions();
      this.loadMaterials();
    });

    // Subject Filter
    safeAttach('materialsSubject', 'change', (e) => {
      this.state.filters.subject = e.target.value;
      this.loadMaterials();
    });

    // Difficulty Filter
    safeAttach('materialsDifficulty', 'change', (e) => {
      this.state.filters.difficulty = e.target.value;
      this.loadMaterials();
    });

    // Search Filter (Debounced)
    let debounceTimer;
    safeAttach('materialsSearch', 'input', (e) => {
      clearTimeout(debounceTimer);
      debounceTimer = setTimeout(() => {
        this.state.filters.search = e.target.value;
        this.loadMaterials();
      }, 500);
    });
  }

  async loadExams() {
    try {
      console.log('[Materials v3] Loading exams metadata...');
      const response = await apiClient.get('/exams'); // Public endpoint
      if (response && response.data) {
        this.state.exams = response.data;
        console.log('[Materials v3] Exams loaded:', this.state.exams.length);
      } else if (Array.isArray(response)) {
        this.state.exams = response;
      }
    } catch (error) {
      console.error('[Materials v3] Failed to load exams:', error);
      this.state.exams = [];
    }
  }

  async updateSubjectOptions() {
    const subjectSelect = document.getElementById('materialsSubject');
    const examCode = this.state.filters.exam;

    if (!subjectSelect) return;

    // Reset to default
    subjectSelect.innerHTML = '<option value="">All Subjects</option>';

    if (!examCode) return;

    if (!this.state.exams || this.state.exams.length === 0) {
      console.warn('[Materials v3] Exam metadata not loaded yet. Retrying in 1s...');
      setTimeout(() => this.updateSubjectOptions(), 1000);
      return;
    }

    // Find Exam ID by Code (case-insensitive)
    const examObj = this.state.exams.find(e => e.code.toLowerCase() === examCode.toLowerCase());

    if (!examObj) {
      console.warn(`[Materials v3] Exam code '${examCode}' not found in metadata.`);
      return;
    }

    try {
      console.log(`[Materials v3] Fetching subjects for Exam ID: ${examObj.id} (${examCode})`);
      // Endpoint: /api/v1/exams/:id/subjects (Protected)
      const response = await apiClient.get(`/exams/${examObj.id}/subjects`);

      const subjects = response.data || response;
      if (Array.isArray(subjects)) {
        const options = subjects.map(s => `<option value="${s.name}">${s.name}</option>`).join('');
        subjectSelect.innerHTML = '<option value="">All Subjects</option>' + options;
        console.log(`[Materials v3] Populated ${subjects.length} subjects.`);
      }
    } catch (error) {
      console.error('[Materials v3] Error fetching subjects:', error);
      // Fallback: If auth error, maybe show nothing or generic?
      // For now, we leave it as "All Subjects"
    }
  }

  async loadMaterials() {
    console.log('[Materials v3] Loading materials...');
    this.renderLoading();

    try {
      // Build Query
      const params = {};
      if (this.state.filters.exam) params.exam_type = this.state.filters.exam;
      if (this.state.filters.subject) params.subject = this.state.filters.subject;
      if (this.state.filters.difficulty && this.state.filters.difficulty !== 'all') {
        params.difficulty = this.state.filters.difficulty;
      }
      if (this.state.filters.search) params.search = this.state.filters.search;

      console.log('[Materials v3] Request Params:', params);

      // API Call
      // Note: API_CONFIG.ENDPOINTS.MATERIALS.LIST is '/materials'
      // Base URL is '/api/v1'
      // Full URL: /api/v1/materials
      const response = await apiClient.get(API_CONFIG.ENDPOINTS.MATERIALS.LIST, params);

      console.log('[Materials v3] Response:', response);

      if (response.data && Array.isArray(response.data)) {
        this.state.materials = response.data;
      } else if (Array.isArray(response)) {
        this.state.materials = response; // Some APIs return array directly
      } else if (response.data && response.data.data) {
        this.state.materials = response.data.data; // Pagination wrapper
      } else {
        this.state.materials = [];
        console.warn('[Materials v3] Unexpected response format', response);
      }

      this.renderList();

    } catch (error) {
      console.error('[Materials v3] Load Error:', error);
      if (error.message.includes('401') || error.message.includes('Session')) {
        this.showLoginPrompt();
      } else {
        this.renderError(error.message);
      }
    }
  }

  renderLoading() {
    const container = document.getElementById('materialsContent');
    if (container) {
      container.innerHTML = `
                <div style="text-align: center; padding: 3rem; color: #666;">
                    <div class="spinner" style="margin-bottom: 1rem; font-size: 2rem;">🔄</div>
                    <h3>Loading Study Materials...</h3>
                </div>
            `;
    }
  }

  renderError(msg) {
    const container = document.getElementById('materialsContent');
    if (container) {
      container.innerHTML = `
                <div style="text-align: center; padding: 3rem; color: #e74c3c;">
                    <h3>⚠️ Unable to Load Materials</h3>
                    <p>${msg}</p>
                    <button class="btn btn-secondary" onclick="studyMaterialsManager.loadMaterials()">Try Again</button>
                    <div style="margin-top: 1rem; font-size: 0.8rem; color: #999;">
                        Debug: Check console for details.
                    </div>
                </div>
            `;
    }
  }

  showLoginPrompt() {
    const container = document.getElementById('materialsContent');
    if (container) {
      container.innerHTML = `
                <div style="text-align: center; padding: 3rem;">
                    <h3>🔒 Login Required</h3>
                    <p>Please log in to access premium study materials.</p>
                    <button class="btn btn-primary" onclick="authManager.showLoginModal()">Log In Now</button>
                </div>
            `;
    }
  }

  renderList() {
    const container = document.getElementById('materialsContent');
    if (!container) return;

    if (this.state.materials.length === 0) {
      container.innerHTML = `
                <div style="text-align: center; padding: 3rem; background: #f8f9fa; border-radius: 8px;">
                    <h3>No materials found</h3>
                    <p>Try adjusting your filters or search terms.</p>
                    <button class="btn btn-secondary" onclick="studyMaterialsManager.resetFilters()">Reset Filters</button>
                </div>
            `;
      return;
    }

    container.innerHTML = `
            <div class="materials-grid" style="display: grid; grid-template-columns: repeat(auto-fill, minmax(300px, 1fr)); gap: 1.5rem;">
                ${this.state.materials.map(item => this.renderCard(item)).join('')}
            </div>
        `;
  }

  renderCard(item) {
    // Badge Colors
    const diffColors = {
      'beginner': 'background: #e6fcf5; color: #0ca678;', // Green
      'intermediate': 'background: #fff9db; color: #f59f00;', // Yellow
      'advanced': 'background: #fff5f5; color: #fa5252;' // Red
    };
    // FIX: Use item.difficulty (API) or fallback to item.difficulty_level
    const diffRaw = item.difficulty || item.difficulty_level || 'beginner';
    const badgeStyle = diffColors[diffRaw.toLowerCase()] || 'background: #f1f3f5; color: #495057;';

    return `
            <div class="card material-card" style="display: flex; flex-direction: column; height: 100%; transition: transform 0.2s;">
                <div style="flex: 1;">
                    <span style="display: inline-block; padding: 0.25rem 0.5rem; border-radius: 4px; font-size: 0.75rem; font-weight: 600; margin-bottom: 0.5rem; ${badgeStyle}">
                        ${diffRaw.toUpperCase()}
                    </span>
                    <h3 style="font-size: 1.1rem; margin-bottom: 0.5rem; color: #2d3436;">${item.title}</h3>
                    <p style="color: #636e72; font-size: 0.9rem; margin-bottom: 1rem; display: -webkit-box; -webkit-line-clamp: 3; -webkit-box-orient: vertical; overflow: hidden;">
                        ${item.description || 'No description available.'}
                    </p>
                </div>
                <div style="border-top: 1px solid #eee; padding-top: 1rem; margin-top: auto; display: flex; justify-content: space-between; align-items: center;">
                    <span style="font-size: 0.8rem; color: #b2bec3;">${item.subject || item.subject_id || 'General'}</span>
                    <button class="btn btn-primary btn-sm" onclick="studyMaterialsManager.viewMaterial('${item.id}')">Read Now</button>
                </div>
            </div>
        `;
  }

  resetFilters() {
    this.state.filters = { exam: '', subject: '', difficulty: 'all', search: '' };

    // Reset DOM
    ['materialsExam', 'materialsSubject', 'materialsSearch'].forEach(id => {
      const el = document.getElementById(id);
      if (el) el.value = '';
    });
    const diff = document.getElementById('materialsDifficulty');
    if (diff) diff.value = 'all';

    this.loadMaterials();
  }

  async viewMaterial(id) {
    console.log('[Materials v3] View material:', id);
    this.renderLoading(); // Optional: show loading on main area or global spinner? 
    // Better to show specific loading or just wait.

    try {
      const response = await apiClient.get(`/materials/${id}`);
      const material = response.data || response;

      this.currentMaterial = material; // Store for export
      this.openViewer(material);
      this.loadMaterials(); // Refresh list in background to update view count?
    } catch (error) {
      console.error('[Materials v3] Failed to load material details:', error);
      alert('Failed to load material: ' + error.message);
      this.renderList(); // Restore list if we were loading
    }
  }

  openViewer(material) {
    const viewer = document.getElementById('materialViewer');
    if (!viewer) return;

    // Populate Fields
    document.getElementById('viewerTitle').textContent = material.title;

    // Meta: Exam • Subject • Time
    const metaText = `${material.exam_type?.toUpperCase() || 'GENERAL'} • ${material.subject?.name || material.subject || 'Subject'} • ${material.estimated_time || 'N/A'}`;
    document.getElementById('viewerMeta').textContent = metaText;

    document.getElementById('viewerDescription').textContent = material.description;

    // Topics
    const topicsContainer = document.getElementById('viewerTopics');
    if (topicsContainer) {
      let topics = [];
      if (typeof material.topics === 'string') {
        try { topics = JSON.parse(material.topics); } catch (e) { topics = [material.topics]; }
      } else if (Array.isArray(material.topics)) {
        topics = material.topics;
      }

      topicsContainer.innerHTML = topics.map(t => `<span class="topic-tag" style="display:inline-block; background:#f1f3f5; padding:2px 8px; border-radius:4px; margin-right:5px; font-size:0.85rem;">${t}</span>`).join('');
    }

    // Body (Markdown rendering)
    const contentDiv = document.getElementById('viewerBody');
    if (contentDiv) {
      // Simple Markdown replacement (Headers, Bold, Lists, Line Breaks)
      let html = (material.content || '')
        .replace(/^# (.*$)/gim, '<h1>$1</h1>')
        .replace(/^## (.*$)/gim, '<h2>$1</h2>')
        .replace(/^### (.*$)/gim, '<h3>$1</h3>')
        .replace(/\*\*(.*?)\*\*/gim, '<strong>$1</strong>')
        .replace(/^\- (.*$)/gim, '<li>$1</li>')
        .replace(/\n/gim, '<br>');

      contentDiv.innerHTML = html;
    }

    // Show Viewer
    viewer.classList.add('active');
    document.body.style.overflow = 'hidden'; // Prevent scrolling bg
  }

  closeViewer() {
    const viewer = document.getElementById('materialViewer');
    if (viewer) {
      viewer.classList.remove('active');
    }
    document.body.style.overflow = '';
    this.currentMaterial = null;
  }

  downloadDocx() {
    if (!this.currentMaterial) return;
    // Use Backend Endpoint
    // /api/v1/materials/:id/export/docx
    const url = `${API_CONFIG.BASE_URL}/materials/${this.currentMaterial.id}/export/docx`;
    // We need to pass auth token? 
    // If endpoint is protected, window.open might fail if cookie not set.
    // But we use access_token in localStorage.

    // Best way: use apiClient to get blob, then download.
    this.downloadFile(url, 'docx');
  }

  downloadPdf() {
    if (!this.currentMaterial) return;
    const url = `${API_CONFIG.BASE_URL}/materials/${this.currentMaterial.id}/export/pdf`;
    this.downloadFile(url, 'pdf');
  }

  async downloadFile(url, type) {
    try {
      // Determine filename
      const filename = `${this.currentMaterial.title.replace(/[^a-z0-9]/gi, '_')}.${type}`;

      const response = await apiClient.get(url, {}, { responseType: 'blob' });
      const blob = response.data || response; // API Client might return data directly

      // Create link
      const downloadUrl = window.URL.createObjectURL(new Blob([blob]));
      const link = document.createElement('a');
      link.href = downloadUrl;
      link.setAttribute('download', filename);
      document.body.appendChild(link);
      link.click();
      link.remove();
    } catch (error) {
      console.error(`[Materials v3] Download ${type} failed:`, error);
      alert(`Download failed. Please try again.`);
    }
  }
}

// Initialize
var studyMaterialsManager = new StudyMaterialsManager();
window.studyMaterialsManager = studyMaterialsManager;
