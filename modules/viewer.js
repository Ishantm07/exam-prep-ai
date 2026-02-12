// Material Viewer & Page Logic Module

// Global variable to store current material for export
let currentMaterialData = null;

// View Material Function - Opens Page View
window.viewMaterial = function (examType, subjectKey, materialId) {
    // Find the material
    let material = null;
    if (window.STUDY_MATERIALS && window.STUDY_MATERIALS[examType] && window.STUDY_MATERIALS[examType].subjects[subjectKey]) {
        const subject = window.STUDY_MATERIALS[examType].subjects[subjectKey];
        material = [...(subject.beginner || []), ...(subject.intermediate || []), ...(subject.advanced || [])].find(m => m.id === materialId);
    }

    if (!material) return;
    currentMaterialData = material;

    // Populate Viewer
    document.getElementById('viewerTitle').textContent = material.title;
    document.getElementById('viewerMeta').textContent = `${window.STUDY_MATERIALS[examType].name} • ${window.STUDY_MATERIALS[examType].subjects[subjectKey].name} • ${material.estimatedTime || 'N/A'}`;
    document.getElementById('viewerDescription').textContent = material.description;

    // Topics
    const topicsContainer = document.getElementById('viewerTopics');
    topicsContainer.innerHTML = (material.topics || []).map(t => `<span class="topic-tag">${t}</span>`).join('');

    // Render Markdown Content
    const contentDiv = document.getElementById('viewerBody');
    // Simple markdown parser (since we don't have a library loaded, maintaining existing logic)
    let htmlContent = material.content
        .replace(/^# (.*$)/gim, '<h1>$1</h1>')
        .replace(/^## (.*$)/gim, '<h2>$1</h2>')
        .replace(/^### (.*$)/gim, '<h3>$1</h3>')
        .replace(/\*\*(.*?)\*\*/gim, '<strong>$1</strong>') // Bold
        .replace(/^\- (.*$)/gim, '<li>$1</li>') // List items
        .replace(/\n\n/gim, '<br><br>'); // Line breaks

    contentDiv.innerHTML = htmlContent;

    // Show Viewer, Hide Main Content
    document.getElementById('materialViewer').classList.add('active');
    document.body.style.overflow = 'hidden'; // Prevent background scrolling
};

window.closeMaterialPage = function () {
    document.getElementById('materialViewer').classList.remove('active');
    document.body.style.overflow = '';
    currentMaterialData = null;
};

window.downloadDocx = function () {
    if (!currentMaterialData) return;

    const content = `
        <html xmlns:o='urn:schemas-microsoft-com:office:office' xmlns:w='urn:schemas-microsoft-com:office:word' xmlns='http://www.w3.org/TR/REC-html40'>
        <head><meta charset='utf-8'><title>${currentMaterialData.title}</title></head>
        <body>
            <h1>${currentMaterialData.title}</h1>
            <p><strong>Summary:</strong> ${currentMaterialData.description}</p>
            <hr>
            ${document.getElementById('viewerBody').innerHTML}
        </body>
        </html>
    `;

    const blob = new Blob(['\ufeff', content], {
        type: 'application/msword'
    });

    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = `${currentMaterialData.title.replace(/[^a-z0-9]/gi, '_').toLowerCase()}.doc`;
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
};

document.addEventListener('DOMContentLoaded', function () {
    // Materials dropdown handler
    const materialsExam = document.getElementById('materialsExam');
    const materialsSubject = document.getElementById('materialsSubject');

    if (materialsExam && materialsSubject) {
        materialsExam.addEventListener('change', function () {
            const examType = this.value;

            if (!examType) {
                materialsSubject.innerHTML = '<option value="">All Subjects</option>';
                return;
            }

            // Get subjects from data
            if (typeof getSubjectsWithMaterials === 'function') {
                const subjects = getSubjectsWithMaterials(examType);
                materialsSubject.innerHTML = '<option value="">All Subjects</option>' +
                    subjects.map(s => '<option value="' + s.id + '">' + s.name + ' (' + s.totalCount + ' materials)</option>').join('');
            }

            // Render materials
            if (typeof STUDY_MATERIALS !== 'undefined') {
                renderMaterialsContent(examType, '');
            }
        });

        materialsSubject.addEventListener('change', function () {
            const examType = materialsExam.value;
            const subjectType = this.value;
            renderMaterialsContent(examType, subjectType);
        });
    }

    // Videos dropdown handler
    const videosExam = document.getElementById('videosExam');
    const videosSubject = document.getElementById('videosSubject');

    if (videosExam && videosSubject) {
        videosExam.addEventListener('change', function () {
            const examType = this.value;

            if (!examType) {
                videosSubject.innerHTML = '<option value="">All Subjects</option>';
                return;
            }

            if (typeof getSubjectsWithVideos === 'function') {
                const subjects = getSubjectsWithVideos(examType);
                videosSubject.innerHTML = '<option value="">All Subjects</option>' +
                    subjects.map(s => '<option value="' + s.id + '">' + s.name + ' (' + s.totalCount + ' videos)</option>').join('');
            }
        });
    }

    // Render materials content function
    function renderMaterialsContent(examType, subjectType) {
        const container = document.getElementById('materialsContent');
        if (!container || typeof STUDY_MATERIALS === 'undefined') return;

        let materials = [];

        if (examType && subjectType) {
            // Specific subject
            const exam = STUDY_MATERIALS[examType];
            if (exam && exam.subjects[subjectType]) {
                const subj = exam.subjects[subjectType];
                materials = [...(subj.beginner || []), ...(subj.intermediate || []), ...(subj.advanced || [])];
                materials = materials.map(m => ({ ...m, examType, examName: exam.name, subject: subj.name, subjectKey: subjectType }));
            }
        } else if (examType) {
            // All subjects in exam
            const exam = STUDY_MATERIALS[examType];
            if (exam) {
                Object.entries(exam.subjects).forEach(([key, subj]) => {
                    const subjMats = [...(subj.beginner || []), ...(subj.intermediate || []), ...(subj.advanced || [])];
                    materials.push(...subjMats.map(m => ({ ...m, examType, examName: exam.name, subject: subj.name, subjectKey: key })));
                });
            }
        } else {
            // All materials
            Object.entries(STUDY_MATERIALS).forEach(([examKey, exam]) => {
                Object.entries(exam.subjects).forEach(([subjKey, subj]) => {
                    const subjMats = [...(subj.beginner || []), ...(subj.intermediate || []), ...(subj.advanced || [])];
                    materials.push(...subjMats.map(m => ({ ...m, examType: examKey, examName: exam.name, subject: subj.name, subjectKey: subjKey })));
                });
            });
        }

        if (materials.length === 0) {
            container.innerHTML = '<div class="card" style="text-align:center;padding:2rem;"><h3>No materials found</h3><p>Try selecting a different exam or subject.</p></div>';
            return;
        }

        const diffColors = { beginner: 'success', intermediate: 'warning', advanced: 'primary' };
        container.innerHTML = materials.map(m => `
      <div class="card card-compact" style="margin-bottom:1rem;">
        <div style="display:flex;justify-content:space-between;align-items:start;flex-wrap:wrap;gap:1rem;margin-bottom:1rem;">
          <div style="flex:1;min-width:250px;">
            <h3 style="margin-bottom:0.5rem;">${m.title}</h3>
            <p style="color:var(--text-secondary);margin-bottom:0.5rem;">${m.description}</p>
            <div style="display:flex;gap:0.5rem;flex-wrap:wrap;">
              <span class="badge badge-primary">${m.examName}</span>
              <span class="badge badge-secondary">${m.subject}</span>
              <span class="badge badge-${diffColors[m.difficulty]}">${m.difficulty.toUpperCase()}</span>
              <span class="badge badge-secondary">⏱️ ${m.estimatedTime}</span>
            </div>
          </div>
          <button class="btn btn-primary btn-sm" onclick="viewMaterial('${m.examType}','${m.subjectKey}','${m.id}')">📖 Read</button>
        </div>
        <div><strong>Topics:</strong> ${m.topics.join(', ')}</div>
      </div>
    `).join('');
    }

    // Initial render
    renderMaterialsContent('', '');

    // =========== VIDEO SECTION FALLBACK ===========
    const videosGrid = document.getElementById('videosGrid');
    const videosSearch = document.getElementById('videosSearch');
    const videosDifficulty = document.getElementById('videosDifficulty');
    // videosExam and videosSubject are already defined above

    function renderVideosContent() {
        if (!videosGrid || typeof window.VIDEO_LIBRARY === 'undefined') return;

        const examType = videosExam ? videosExam.value : '';
        const subjectFilter = videosSubject ? videosSubject.value : '';
        const difficultyFilter = videosDifficulty ? videosDifficulty.value : 'all';
        const searchQuery = videosSearch ? videosSearch.value.toLowerCase() : '';

        // Helper to get videos
        let videos = [];
        if (examType) {
            const exam = window.VIDEO_LIBRARY[examType];
            if (exam) {
                // specific exam
                if (subjectFilter) {
                    const playlist = exam.playlists[subjectFilter];
                    if (playlist) {
                        ['beginner', 'intermediate', 'advanced'].forEach(level => {
                            if (difficultyFilter === 'all' || difficultyFilter === level) {
                                (playlist[level] || []).forEach(v => videos.push({ ...v, subject: playlist.name }));
                            }
                        });
                    }
                } else {
                    // all subjects in exam
                    Object.values(exam.playlists).forEach(playlist => {
                        Object.keys(playlist).forEach(key => {
                            if (['beginner', 'intermediate', 'advanced'].includes(key)) {
                                if (difficultyFilter === 'all' || difficultyFilter === key) {
                                    (playlist[key] || []).forEach(v => videos.push({ ...v, subject: playlist.name }));
                                }
                            }
                        });
                    });
                }
            }
        } else {
            // all exams
            Object.entries(window.VIDEO_LIBRARY).forEach(([eType, exam]) => {
                Object.values(exam.playlists).forEach(playlist => {
                    Object.keys(playlist).forEach(key => {
                        if (['beginner', 'intermediate', 'advanced'].includes(key)) {
                            if (difficultyFilter === 'all' || difficultyFilter === key) {
                                (playlist[key] || []).forEach(v => videos.push({ ...v, subject: playlist.name, examName: exam.name }));
                            }
                        }
                    });
                });
            });
        }

        // Search filter
        if (searchQuery) {
            videos = videos.filter(v =>
                v.title.toLowerCase().includes(searchQuery) ||
                v.description.toLowerCase().includes(searchQuery)
            );
        }

        if (videos.length === 0) {
            videosGrid.innerHTML = '<div class="card" style="grid-column:1/-1;text-align:center;padding:2rem;"><h3>No videos found</h3><p>Try adjusting your search or filters.</p></div>';
            return;
        }

        videosGrid.innerHTML = videos.map(v => `
        <div class="card card-compact">
            <div style="position:relative;padding-bottom:56.25%;height:0;overflow:hidden;border-radius:0.5rem;margin-bottom:1rem;background:#000;">
                <img src="https://img.youtube.com/vi/${v.youtubeId}/hqdefault.jpg" style="position:absolute;top:0;left:0;width:100%;height:100%;object-fit:cover;opacity:0.8;">
                <a href="https://www.youtube.com/watch?v=${v.youtubeId}" target="_blank" style="position:absolute;top:50%;left:50%;transform:translate(-50%,-50%);background:rgba(255,0,0,0.9);color:white;border:none;border-radius:50%;width:50px;height:50px;font-size:1.5rem;cursor:pointer;display:flex;align-items:center;justify-content:center;text-decoration:none;">▶</a>
                <div style="position:absolute;bottom:0.5rem;right:0.5rem;background:rgba(0,0,0,0.8);color:white;padding:0.25rem 0.5rem;border-radius:0.25rem;font-size:0.8rem;">${v.duration}</div>
            </div>
            <h3 style="font-size:1.1rem;margin-bottom:0.5rem;line-height:1.4;">${v.title}</h3>
            <div style="display:flex;justify-content:space-between;align-items:center;font-size:0.9rem;color:var(--text-secondary);margin-bottom:0.5rem;">
                <span>${v.channel}</span>
                <span>${v.views} views</span>
            </div>
            <div style="display:flex;gap:0.5rem;flex-wrap:wrap;">
                ${v.examName ? `<span class="badge badge-primary">${v.examName}</span>` : ''}
                <span class="badge badge-secondary">${v.subject}</span>
                <span class="badge badge-${v.difficulty === 'beginner' ? 'success' : v.difficulty === 'intermediate' ? 'warning' : 'primary'}">${v.difficulty}</span>
            </div>
        </div>
    `).join('');
    }

    // Hook up listeners
    if (videosExam) videosExam.addEventListener('change', () => { setTimeout(renderVideosContent, 100); });
    if (videosSubject) videosSubject.addEventListener('change', renderVideosContent);
    if (videosDifficulty) videosDifficulty.addEventListener('change', renderVideosContent);
    if (videosSearch) videosSearch.addEventListener('input', renderVideosContent);

    // Initial render
    renderVideosContent();

    // =========== SYLLABUS SECTION FALLBACK ===========
    const syllabusExam = document.getElementById('syllabusExam');
    const syllabusSubject = document.getElementById('syllabusSubject');
    const syllabusYear = document.getElementById('syllabusYear');
    const syllabusContent = document.getElementById('syllabusContent');

    function renderSyllabusContent() {
        if (!syllabusContent || typeof window.SYLLABUS_DATA === 'undefined') return;

        const examType = syllabusExam ? syllabusExam.value : '';
        const subjectFilter = syllabusSubject ? syllabusSubject.value : '';
        const yearFilter = syllabusYear ? syllabusYear.value : '';

        if (!examType) {
            syllabusContent.innerHTML = '<div class="card" style="text-align:center;padding:2rem;"><h3>Select an Exam</h3><p>Choose an exam category to view the syllabus.</p></div>';
            return;
        }

        const examData = window.SYLLABUS_DATA[examType];
        if (!examData) {
            syllabusContent.innerHTML = '<div class="card" style="text-align:center;padding:2rem;"><h3>No syllabus data</h3></div>';
            return;
        }

        const examName = window.EXAM_DATA && window.EXAM_DATA[examType] ? window.EXAM_DATA[examType].name : examType;
        let html = '';

        examData.subjects.forEach(subject => {
            if (subjectFilter && subjectFilter !== subject) return;

            Object.entries(examData.yearRanges).forEach(([year, yearData]) => {
                if (yearFilter && yearFilter !== year) return;

                // Find matching subject key
                const subjectKey = subject.toLowerCase().replace(/[^a-z]/g, '');
                const subjectData = yearData[subjectKey] || yearData.general;

                if (subjectData) {
                    const topicsHtml = typeof subjectData === 'string'
                        ? `<p>${subjectData}</p>`
                        : `<div style="margin-bottom:1rem;"><h4 style="margin-bottom:0.5rem;">📚 Topics:</h4><ul style="margin-left:1rem;color:var(--text-secondary);">${(subjectData.topics || []).map(t => `<li style="margin-bottom:0.25rem;">${t}</li>`).join('')}</ul></div>${subjectData.changes ? `<div style="padding:0.75rem;background:var(--bg-secondary);border-radius:0.5rem;border-left:3px solid var(--primary);"><strong>📌 Changes:</strong> ${subjectData.changes}</div>` : ''}`;

                    html += `
                <div class="card" style="margin-bottom:1rem;">
                  <div style="display:flex;justify-content:space-between;align-items:start;margin-bottom:1rem;flex-wrap:wrap;gap:0.5rem;">
                    <div>
                      <h3 style="margin-bottom:0.5rem;">${subject}</h3>
                      <div style="display:flex;gap:0.5rem;flex-wrap:wrap;">
                        <span class="badge badge-primary">${examName}</span>
                        <span class="badge badge-success">${year}</span>
                      </div>
                    </div>
                  </div>
                  ${topicsHtml}
                </div>
              `;
                }
            });
        });

        syllabusContent.innerHTML = html || '<div class="card" style="text-align:center;padding:2rem;"><h3>No syllabus found</h3><p>Try adjusting your filters.</p></div>';
    }

    function updateSyllabusSubjects() {
        if (!syllabusSubject || typeof window.SYLLABUS_DATA === 'undefined') return;

        const examType = syllabusExam ? syllabusExam.value : '';

        if (!examType) {
            syllabusSubject.innerHTML = '<option value="">All Subjects</option>';
            return;
        }

        const examData = window.SYLLABUS_DATA[examType];
        if (!examData || !examData.subjects) {
            syllabusSubject.innerHTML = '<option value="">All Subjects</option>';
            return;
        }

        syllabusSubject.innerHTML = '<option value="">All Subjects</option>' +
            examData.subjects.map(s => `<option value="${s}">${s}</option>`).join('');
    }

    if (syllabusExam) {
        syllabusExam.addEventListener('change', function () {
            updateSyllabusSubjects();
            renderSyllabusContent();
        });

        // Initial sync
        updateSyllabusSubjects();
        renderSyllabusContent();
    }

    if (syllabusSubject) {
        syllabusSubject.addEventListener('change', renderSyllabusContent);
    }

    if (syllabusYear) {
        syllabusYear.addEventListener('change', renderSyllabusContent);
    }
});
