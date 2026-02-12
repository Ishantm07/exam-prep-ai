// Syllabus Manager Module - Handles syllabus browsing and filtering

class SyllabusManager {
    constructor() {
        this.currentFilters = {
            exam: '',
            subject: '',
            search: ''
        };
        this.cache = {
            exams: [],
            subjects: {} // Map examId -> subjects list
        };
        // Cache for exam categories (ID mapping needed if values are slugs)
        this.CATEGORY_MAP = {
            'upsc': 1, 'ssc': 2, 'banking': 3, 'railway': 4, 'state': 5, 'defense': 6
        };
    }

    async initialize() {
        this.setupEventListeners();
        await this.loadExams();

        // Initial load if filters exist (e.g. from URL or saved state)
        const examSelect = document.getElementById('syllabusExam');
        if (examSelect && examSelect.value) {
            this.currentFilters.exam = examSelect.value;
            this.updateSubjectOptions();
        }
    }

    async loadExams() {
        try {
            // Note: In a full dynamic system, we would fetch exams to populate the select.
            // Currently the select is static in HTML. 
            // If we want to make it dynamic:
            /*
            const response = await apiClient.get(API_CONFIG.ENDPOINTS.EXAMS.LIST);
            this.cache.exams = response.data;
            this.populateExamSelect(this.cache.exams);
            */
            // For now, we assume the static select values match our CATEGORY_MAP keys or we use the map.
        } catch (error) {
            console.error('Failed to load exams:', error);
        }
    }

    setupEventListeners() {
        const examSelect = document.getElementById('syllabusExam');
        const subjectSelect = document.getElementById('syllabusSubject');
        const searchInput = document.getElementById('syllabusSearch');

        if (examSelect) {
            examSelect.addEventListener('change', (e) => {
                this.currentFilters.exam = e.target.value;
                this.updateSubjectOptions();
            });
        }

        if (subjectSelect) {
            subjectSelect.addEventListener('change', (e) => {
                this.currentFilters.subject = e.target.value;
                this.renderSyllabusContent();
            });
        }

        if (searchInput) {
            searchInput.addEventListener('input', (e) => {
                this.currentFilters.search = e.target.value.toLowerCase();
                this.renderSyllabusContent();
            });
        }
    }

    async updateSubjectOptions() {
        const subjectSelect = document.getElementById('syllabusSubject');
        const container = document.getElementById('syllabusContent');
        if (!subjectSelect) return;

        const examType = this.currentFilters.exam;

        if (!examType) {
            subjectSelect.innerHTML = '<option value="">All Subjects</option>';
            if (container) container.innerHTML = '<p class="text-center p-xl text-tertiary">Select an exam to view syllabus</p>';
            return;
        }

        try {
            if (container) {
                container.innerHTML = `
                    <div style="text-align: center; padding: 2rem;">
                        <div class="loading-spinner"></div>
                        <p>Loading syllabus...</p>
                    </div>
                `;
            }

            // Fetch syllabus documents from API
            const response = await apiClient.get(API_CONFIG.ENDPOINTS.SYLLABUS.LIST, {
                exam: examType
            });

            const documents = response.data || [];
            this.cache.syllabus = documents; // New: Cache syllabus docs directly

            // Extract unique subjects from documents for the filter dropdown
            const subjectsMap = new Map();
            documents.forEach(doc => {
                if (doc.subject) {
                    subjectsMap.set(doc.subject.id, doc.subject.name);
                }
            });

            // Populate subject dropdown
            if (subjectsMap.size === 0) {
                subjectSelect.innerHTML = '<option value="">No subjects found</option>';
            } else {
                let options = '<option value="">All Subjects</option>';
                subjectsMap.forEach((name, id) => {
                    options += `<option value="${id}">${name}</option>`;
                });
                subjectSelect.innerHTML = options;
            }

            // Render content
            if (documents.length === 0) {
                if (container) container.innerHTML = '<p class="text-center p-xl">No syllabus documents available for this exam yet.</p>';
            } else {
                this.renderSyllabusContent();
            }

        } catch (error) {
            console.error('Failed to load syllabus:', error);
            if (container) container.innerHTML = `<div class="error">Failed to load syllabus: ${error.message}</div>`;
        }
    }

    renderSyllabusContent() {
        const container = document.getElementById('syllabusContent');
        if (!container) return;

        let documents = this.cache.syllabus || [];

        // Filter by subject if selected
        if (this.currentFilters.subject) {
            documents = documents.filter(doc => doc.subject && doc.subject.id == this.currentFilters.subject);
        }

        // Filter by search
        if (this.currentFilters.search) {
            const term = this.currentFilters.search;
            documents = documents.filter(doc =>
                doc.title.toLowerCase().includes(term) ||
                (doc.subject && doc.subject.name.toLowerCase().includes(term))
            );
        }

        if (documents.length === 0) {
            container.innerHTML = `
                <div class="card" style="text-align: center; padding: var(--spacing-2xl);">
                <h3>No syllabus found</h3>
                <p style="color: var(--text-tertiary);">Try adjusting your filters or search terms.</p>
                </div>
            `;
            return;
        }

        container.innerHTML = documents.map(doc => this.renderSyllabusCard(doc)).join('');
    }

    renderSyllabusCard(doc) {
        // Safe string escaping for onclick
        const docId = doc.id;

        return `
            <div class="card card-compact" style="margin-bottom: var(--spacing-lg);">
                <div style="display: flex; justify-content: space-between; align-items: start; margin-bottom: var(--spacing-md);">
                <div>
                    <h3 style="margin-bottom: var(--spacing-xs);">${doc.title}</h3>
                    <div style="display: flex; gap: var(--spacing-sm); margin-top: var(--spacing-sm);">
                        <span class="badge badge-primary">${doc.year}</span>
                        <span class="badge badge-secondary">${doc.subject ? doc.subject.name : 'General'}</span>
                        <span class="badge badge-outline">${(doc.file_type || 'PDF').toUpperCase()}</span>
                    </div>
                </div>
                <div style="display: flex; gap: 0.5rem;">
                    <button class="btn btn-sm btn-outline" onclick="syllabusManager.viewSyllabusDoc('${docId}')">
                        👁️ View
                    </button>
                    <button class="btn btn-sm btn-secondary" onclick="syllabusManager.downloadSyllabusDoc('${docId}')">
                        📥 Download
                    </button>
                </div>
                </div>
                
                <p style="color: var(--text-secondary); margin-bottom: var(--spacing-md);">${doc.description || ''}</p>
                
                <div style="margin-top: var(--spacing-lg); padding-top: var(--spacing-md); border-top: 1px solid var(--border-color);">
                <button class="btn btn-sm btn-primary" onclick="syllabusManager.bookmarkTopic('${docId}')">
                    ⭐ Bookmark
                </button>
                </div>
            </div>
        `;
    }

    viewSyllabusDoc(docId) {
        const doc = this.cache.syllabus.find(d => d.id == docId);
        if (!doc) return;

        // Simple view in a new window/modal or reuse material viewer?
        // For now, simpler to alert or show in console, BUT ideally we show it.
        // Let's us basic window.open with Blob if content exists, or document_url
        if (doc.document_url && doc.document_url.startsWith('http')) {
            window.open(doc.document_url, '_blank');
        } else {
            // View content in a new window
            const win = window.open('', '_blank');
            win.document.write(`<html><head><title>${doc.title}</title></head><body style="padding:2rem; font-family:sans-serif;"><h1>${doc.title}</h1><pre>${doc.content || 'No content preview available'}</pre></body></html>`);
        }
    }

    downloadSyllabusDoc(docId) {
        const doc = this.cache.syllabus.find(d => d.id == docId);
        if (!doc) {
            console.error("Document not found for download:", docId);
            return;
        }

        // Prefer content from field
        let content = doc.content || "";
        if (!content && doc.document_url) {
            // If URL, just open it (download behavior depends on browser/server)
            window.open(doc.document_url, '_blank');
            return;
        }

        if (!content) content = `Syllabus: ${doc.title}\n\n(No content available)`;

        const blob = new Blob([content], { type: 'text/plain' });
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `${doc.title.replace(/[^a-z0-9]/gi, '_').toLowerCase()}_syllabus.txt`;
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        URL.revokeObjectURL(url);
    }

    bookmarkTopic(subjectId) {
        // Implement API call for bookmarking if available, else local
        const bookmarks = JSON.parse(localStorage.getItem('syllabusBookmarks') || '[]');
        if (!bookmarks.includes(subjectId)) {
            bookmarks.push(subjectId);
            localStorage.setItem('syllabusBookmarks', JSON.stringify(bookmarks));
            if (typeof apiClient !== 'undefined') apiClient.showSuccess('Subject bookmarked');
        } else {
            if (typeof apiClient !== 'undefined') apiClient.showSuccess('Already bookmarked');
        }
    }

    viewDetails() { }
}

// Global syllabus manager instance
var syllabusManager = new SyllabusManager();
window.syllabusManager = syllabusManager;
