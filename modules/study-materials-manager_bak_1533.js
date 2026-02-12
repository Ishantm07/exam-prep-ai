// Study Materials Manager 2.1 - "Visual Debugger Version"
class StudyMaterialsManager {
  constructor() {
    this.state = {
      filters: {
        exam: '',
        subject: '',
        difficulty: 'all',
        search: ''
      },
      loading: false,
      error: null,
      subjects: []
    };

    // Bind methods
    this.handleFilterChange = this.handleFilterChange.bind(this);
    this.retryLoading = this.retryLoading.bind(this);

    // Setup Visual Debugger
    this.setupVisualDebugger();
    this.log('Constructor called');
  }

  setupVisualDebugger() {
    if (document.getElementById('visual-debugger')) return;
    const div = document.createElement('div');
    div.id = 'visual-debugger';
    div.style.cssText = `
            position: fixed;
            bottom: 10px;
            right: 10px;
            width: 300px;
            height: 200px;
            background: rgba(0,0,0,0.8);
            color: #0f0;
            font-family: monospace;
            font-size: 10px;
            padding: 10px;
            z-index: 99999;
            overflow-y: auto;
            pointer-events: none;
            border-radius: 8px;
        `;
    document.body.appendChild(div);
    this.log('Visual Debugger Initialized');
  }

  log(msg) {
    console.log('[Materials]', msg);
    const debug = document.getElementById('visual-debugger');
    if (debug) {
      const line = document.createElement('div');
      line.textContent = `> ${msg}`;
      debug.appendChild(line);
      debug.scrollTop = debug.scrollHeight;
    }
  }

  initialize() {
    this.log('Initialize called');
    this.setupEventListeners();

    // Check Auth
    const authUser = window.authManager && window.authManager.currentUser;
    this.log(`Auth User: ${authUser ? authUser.email : 'NULL'}`);

    if (authUser) {
      this.loadMaterials();
    } else {
      this.log('Showing Login Prompt (Init)');
      this.showLoginPrompt();
    }

    window.addEventListener('auth:login', () => {
      this.log('Event: auth:login');
      this.loadMaterials();
    });

    window.addEventListener('auth:logout', () => {
      this.log('Event: auth:logout');
      this.showLoginPrompt();
    });
  }

  setupEventListeners() {
    this.log('Setting up Event Listeners');
    const examSelect = document.getElementById('materialsExam');
    const subjectSelect = document.getElementById('materialsSubject');

    if (examSelect) {
      examSelect.addEventListener('change', (e) => {
        this.state.filters.exam = e.target.value;
        this.log(`Filter Exam: ${e.target.value}`);
        this.state.filters.subject = ''; // Reset subject
        this.updateSubjectOptions();
        this.loadMaterials();
      });
    }

    if (subjectSelect) {
      subjectSelect.addEventListener('change', (e) => {
        this.state.filters.subject = e.target.value;
        this.log(`Filter Subject: ${e.target.value}`);
        this.loadMaterials();
      });
    }

    // Difficulty and Search listeners... (omitted for brevity but assumed similar)
    const diffSelect = document.getElementById('materialsDifficulty');
    if (diffSelect) {
      diffSelect.addEventListener('change', (e) => {
        this.state.filters.difficulty = e.target.value;
        this.log(`Filter Difficulty: ${e.target.value}`);
        this.loadMaterials();
      });
    }
  }

  async updateSubjectOptions() {
    const subjectSelect = document.getElementById('materialsSubject');
    if (!subjectSelect) return;

    const examType = this.state.filters.exam;
    this.log(`Update Subjects for: ${examType}`);

    if (!examType) {
      subjectSelect.innerHTML = '<option value="">All Subjects</option>';
      return;
    }

    try {
      subjectSelect.disabled = true;
      const response = await apiClient.get(API_CONFIG.ENDPOINTS.MATERIALS.STATS, { exam_type: examType });
      const stats = response.data || [];
      this.log(`Subjects loaded: ${stats.length}`);

      subjectSelect.innerHTML = '<option value="">All Subjects</option>' +
        stats.map(s => `<option value="${s.subject}">${s.subject} (${s.total})</option>`).join('');

      subjectSelect.disabled = false;
    } catch (error) {
      this.log(`Error loading subjects: ${error.message}`);
      subjectSelect.disabled = false;
    }
  }

  // Compatibility method
  renderMaterials() {
    this.log('renderMaterials (Alias) called');
    this.loadMaterials();
  }

  async loadMaterials() {
    this.log('loadMaterials called');
    this.setLoading(true);

    try {
      const params = {
        exam_type: this.state.filters.exam,
        subject: this.state.filters.subject,
        difficulty: (this.state.filters.difficulty !== 'all') ? this.state.filters.difficulty : undefined,
        search: this.state.filters.search
      };

      this.log(`API Request: ${JSON.stringify(params)}`);

      const response = await apiClient.get(API_CONFIG.ENDPOINTS.MATERIALS.LIST, params);
      const materials = response.data.data || [];
      this.log(`API Response: ${materials.length} items`);

      this.rendermaterialsList(materials);

    } catch (error) {
      this.log(`API Error: ${error.message}`);
      if (error.message.includes('401') || error.message.includes('Session')) {
        this.showLoginPrompt();
      } else {
        this.showErrorState(error.message);
      }
    } finally {
      this.setLoading(false);
    }
  }

  rendermaterialsList(materials) {
    const container = document.getElementById('materialsContent');
    if (!container) {
      this.log('ERROR: #materialsContent NOT FOUND');
      return;
    }

    this.log('Rendering List...');

    if (materials.length === 0) {
      container.innerHTML = `
                <div class="card" style="text-align: center; padding: 3rem;">
                    <h3>No study materials found</h3>
                    <p>Debug: ${JSON.stringify(this.state.filters)}</p>
                    <button class="btn btn-secondary" onclick="studyMaterialsManager.resetFilters()">
                        🔄 Reset All Filters
                    </button>
                </div>
            `;
      return;
    }

    container.innerHTML = materials.map(item => this.renderCard(item)).join('');
    this.log('Render Complete');
  }

  renderCard(material) {
    const diffColor = {
      'beginner': 'success',
      'intermediate': 'warning',
      'advanced': 'danger'
    }[material.difficulty_level.toLowerCase()] || 'primary';

    return `
            <div class="card card-compact" style="margin-bottom: 1rem;">
                <div style="display: flex; justify-content: space-between; gap: 1rem;">
                    <div>
                        <h3>${material.title}</h3>
                        <p>${material.description}</p>
                        <span class="badge badge-${diffColor}">${material.difficulty_level}</span>
                    </div>
                     <div>
                        <button class="btn btn-primary btn-sm">Read</button>
                    </div>
                </div>
            </div>
        `;
  }

  setLoading(isLoading) {
    const container = document.getElementById('materialsContent');
    if (isLoading && container) {
      container.innerHTML = '<div style="padding:2rem; text-align:center;">Loading...</div>';
    }
  }

  showLoginPrompt() {
    const container = document.getElementById('materialsContent');
    if (container) {
      container.innerHTML = `
                <div class="card" style="text-align: center; padding: 3rem; border: 2px dashed red;">
                    <h3>Session Expired</h3>
                    <button class="btn btn-primary" onclick="authManager.logout()">Log In</button>
                </div>
            `;
    }
  }

  showErrorState(msg) {
    const container = document.getElementById('materialsContent');
    if (container) {
      container.innerHTML = `
                <div class="card" style="text-align: center; color: red;">
                    <h3>Error</h3>
                    <p>${msg}</p>
                    <button class="btn btn-secondary" onclick="studyMaterialsManager.retryLoading()">Retry</button>
                </div>
            `;
    }
  }

  retryLoading() { this.loadMaterials(); }

  resetFilters() {
    this.log('Reset Filters');
    this.state.filters = { exam: '', subject: '', difficulty: 'all', search: '' };
    // Reset DOM elements...
    const examSelect = document.getElementById('materialsExam');
    if (examSelect) examSelect.value = '';
    this.loadMaterials();
  }

  // Compatibility
  viewMaterial(id) { console.log('view', id); }
  downloadMaterial(id) { console.log('down', id); }
}

const studyMaterialsManager = new StudyMaterialsManager();
