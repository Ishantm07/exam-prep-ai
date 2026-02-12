// Test Engine Module - Handles all test/quiz functionality

class TestEngine {
  constructor() {
    this.currentTest = null;
    this.currentQuestionIndex = 0;
    this.userAnswers = [];
    this.startTime = null;
    this.timerInterval = null;
    this.testConfig = null;
    this.questionTimers = [];
  }

  // Initialize test with configuration using API
  async startTest(config) {
    this.testConfig = config;
    const startBtn = document.getElementById('startTestBtn');

    try {
      if (startBtn) apiClient.showLoading(startBtn);

      // Map string IDs to integers (temporary mapping until App.js generic refactor)
      // This allows existing App.js logic to work with backend seeded data
      const CATEGORY_MAP = {
        'upsc': 1, 'ssc': 2, 'banking': 3, 'railway': 4, 'state': 5, 'defense': 6
      };

      const examId = CATEGORY_MAP[config.examType] || 1;

      // Determine Subject ID: this is tricky without fetching subjects first.
      // For now, we'll try to let the backend find questions by Subject Name if possible,
      // OR we fetch subjects for the exam and find the ID.
      // Let's do the latter for robustness.
      let subjectId = config.subject;

      // Only perform lookup if subject is provided as a string (legacy/direct call)
      // App.js now passes parseInt(subjectId), so this block is skipped for normal flows
      if (typeof config.subject === 'string') {
        const subjectsResp = await apiClient.get(API_CONFIG.ENDPOINTS.EXAMS.SUBJECTS(examId));
        const subject = subjectsResp.data.find(s =>
          s.name.toLowerCase() === config.subjectName.toLowerCase() ||
          s.code.toLowerCase() === config.subject.toLowerCase()
        );
        subjectId = subject ? subject.id : null;
      }

      const response = await apiClient.post(API_CONFIG.ENDPOINTS.TESTS.START, {
        exam_category_id: examId,
        subject_id: subjectId, // Can be null, backend handles it
        difficulty_level: config.difficulty,
        question_count: parseInt(config.questionCount)
      });

      const testData = response.data;

      // Map API questions to internal format
      const questions = testData.questions.map(q => ({
        id: q.id,
        question: q.question_text,
        options: typeof q.options === 'string' ? JSON.parse(q.options) : q.options,
        correct: q.correct_answer,
        explanation: q.explanation,
        difficulty: q.difficulty_level,
        marksPositive: q.marks_positive,
        marksNegative: q.marks_negative
      }));

      this.currentTest = {
        id: testData.test_id,
        questions: questions,
        config: config,
        timeLimit: testData.time_limit_seconds
      };

      this.currentQuestionIndex = 0;
      this.userAnswers = new Array(questions.length).fill(null);
      this.questionTimers = new Array(questions.length).fill(0); // Track time per question
      this.startTime = Date.now();
      this.lastQuestionTime = Date.now();

      this.renderTestInterface();
      this.startTimer();

    } catch (error) {
      console.error('Failed to start test:', error);
      apiClient.showError(error.message || 'Failed to start test. Please try again.');
    } finally {
      if (startBtn) apiClient.hideLoading(startBtn);
    }
  }

  renderTestInterface() {
    const testInterface = document.getElementById('testInterface');
    testInterface.style.display = 'block';

    // Hide dashboard/main content
    if (window.app) {
      document.querySelector('.main').style.display = 'none';
      document.querySelector('.header').style.display = 'none';
    }

    testInterface.innerHTML = `
      <div style="background: var(--glass-bg); backdrop-filter: blur(20px); border-bottom: 1px solid var(--glass-border); position: sticky; top: 0; z-index: 100;">
        <div class="container">
          <div style="display: flex; justify-content: space-between; align-items: center; padding: var(--spacing-md) 0;">
            <div>
              <h3 style="margin: 0;">${this.testConfig.examName} - ${this.testConfig.subjectName}</h3>
              <p style="margin: 0; font-size: 0.9rem; color: var(--text-tertiary);">
                Question ${this.currentQuestionIndex + 1} of ${this.currentTest.questions.length}
              </p>
            </div>
            <div style="display: flex; gap: var(--spacing-lg); align-items: center;">
              <div style="text-align: center;">
                <div style="font-size: 0.85rem; color: var(--text-tertiary);">Time Remaining</div>
                <div id="testTimer" style="font-size: 1.5rem; font-weight: 700; color: var(--primary);"></div>
              </div>
              <button class="btn btn-secondary" onclick="testEngine.exitTest()">Exit Test</button>
            </div>
          </div>
        </div>
      </div>

      <div class="container" style="padding: var(--spacing-2xl) var(--spacing-lg);">
        <div class="grid" style="grid-template-columns: 1fr 300px; gap: var(--spacing-xl);">
          <!-- Question Area -->
          <div>
            <div class="card" id="questionCard">
              <!-- Question will be rendered here -->
            </div>
            
            <div style="display: flex; justify-content: space-between; margin-top: var(--spacing-lg);">
              <button class="btn btn-secondary" onclick="testEngine.previousQuestion()" 
                      ${this.currentQuestionIndex === 0 ? 'disabled' : ''}>
                ← Previous
              </button>
              <button class="btn btn-primary" onclick="testEngine.nextQuestion()">
                ${this.currentQuestionIndex === this.currentTest.questions.length - 1 ? 'Review Answers' : 'Next →'}
              </button>
            </div>
          </div>

          <!-- Question Navigation Panel -->
          <div>
            <div class="card card-compact" style="position: sticky; top: 100px;">
              <h4 style="margin-bottom: var(--spacing-md);">Question Palette</h4>
              <div style="display: grid; grid-template-columns: repeat(5, 1fr); gap: var(--spacing-xs);" id="questionPalette">
                <!-- Palette will be rendered here -->
              </div>
              <div style="margin-top: var(--spacing-lg); font-size: 0.85rem;">
                <div style="display: flex; align-items: center; gap: var(--spacing-sm); margin-bottom: var(--spacing-xs);">
                  <div style="width: 24px; height: 24px; background: var(--success); border-radius: 4px;"></div>
                  <span>Answered</span>
                </div>
                <div style="display: flex; align-items: center; gap: var(--spacing-sm); margin-bottom: var(--spacing-xs);">
                  <div style="width: 24px; height: 24px; background: var(--bg-tertiary); border-radius: 4px;"></div>
                  <span>Not Answered</span>
                </div>
                <div style="display: flex; align-items: center; gap: var(--spacing-sm);">
                  <div style="width: 24px; height: 24px; background: var(--primary); border-radius: 4px;"></div>
                  <span>Current</span>
                </div>
              </div>
              <button class="btn btn-success btn-lg" onclick="testEngine.submitTest()" 
                      style="width: 100%; margin-top: var(--spacing-lg);">
                Submit Test
              </button>
            </div>
          </div>
        </div>
      </div>
    `;

    // Inject modal into the interface
    testInterface.insertAdjacentHTML('beforeend', `
       <div id="customConfirmModal" style="display: none; position: fixed; top: 0; left: 0; width: 100%; height: 100%; background: rgba(0,0,0,0.5); z-index: 1000; align-items: center; justify-content: center;">
         <div style="background: var(--bg-primary); padding: var(--spacing-xl); border-radius: var(--radius-lg); max-width: 400px; width: 90%; text-align: center; box-shadow: 0 4px 20px rgba(0,0,0,0.2);">
           <h3 id="confirmTitle" style="margin-bottom: var(--spacing-md);">Confirmation</h3>
           <p id="confirmMessage" style="margin-bottom: var(--spacing-xl); color: var(--text-secondary);">Are you sure?</p>
           <div style="display: flex; gap: var(--spacing-md); justify-content: center;">
             <button class="btn btn-secondary" onclick="testEngine.closeConfirmModal()">Cancel</button>
             <button class="btn btn-primary" id="confirmActionBtn">Confirm</button>
           </div>
         </div>
       </div>
    `);

    this.renderQuestion();
    this.renderPalette();
  }

  showConfirmModal(message, onConfirm) {
    const modal = document.getElementById('customConfirmModal');
    const msgEl = document.getElementById('confirmMessage');
    const actionBtn = document.getElementById('confirmActionBtn');

    if (modal && msgEl && actionBtn) {
      msgEl.textContent = message;
      // Clone button to remove old event listeners
      const newBtn = actionBtn.cloneNode(true);
      actionBtn.parentNode.replaceChild(newBtn, actionBtn);

      newBtn.onclick = () => {
        onConfirm();
        this.closeConfirmModal();
      };

      modal.style.display = 'flex';
    }
  }

  closeConfirmModal() {
    const modal = document.getElementById('customConfirmModal');
    if (modal) modal.style.display = 'none';
  }

  renderQuestion() {
    const question = this.currentTest.questions[this.currentQuestionIndex];
    const questionCard = document.getElementById('questionCard');

    questionCard.innerHTML = `
      <div style="margin-bottom: var(--spacing-lg);">
        <span class="badge badge-primary">${question.difficulty.toUpperCase()}</span>
        <span class="badge badge-success" style="margin-left: var(--spacing-sm);">+${question.marksPositive || 4} / ${question.marksNegative || -1} marks</span>
      </div>
      
      <h3 style="margin-bottom: var(--spacing-xl);">${question.question}</h3>
      
      <div id="optionsContainer">
        ${question.options.map((option, index) => `
          <div class="option-item" onclick="testEngine.selectAnswer(${index})" 
               style="padding: var(--spacing-md); margin-bottom: var(--spacing-sm); 
                      background: var(--bg-secondary); border: 2px solid ${this.userAnswers[this.currentQuestionIndex] === index ? 'var(--primary)' : 'var(--border-color)'}; 
                      border-radius: var(--radius-md); cursor: pointer; transition: all var(--transition-base);">
            <div style="display: flex; align-items: center; gap: var(--spacing-md);">
              <div style="width: 24px; height: 24px; border-radius: 50%; border: 2px solid var(--primary); 
                          display: flex; align-items: center; justify-content: center;
                          background: ${this.userAnswers[this.currentQuestionIndex] === index ? 'var(--primary)' : 'transparent'};">
                ${this.userAnswers[this.currentQuestionIndex] === index ? '<span style="color: white; font-size: 0.8rem;">✓</span>' : ''}
              </div>
              <span style="font-weight: 500;">${String.fromCharCode(65 + index)}. ${option}</span>
            </div>
          </div>
        `).join('')}
      </div>
    `;
  }

  renderPalette() {
    const palette = document.getElementById('questionPalette');
    palette.innerHTML = this.currentTest.questions.map((_, index) => {
      let bgColor = 'var(--bg-tertiary)';
      if (index === this.currentQuestionIndex) {
        bgColor = 'var(--primary)';
      } else if (this.userAnswers[index] !== null) {
        bgColor = 'var(--success)';
      }

      return `
        <div onclick="testEngine.goToQuestion(${index})" 
             style="padding: var(--spacing-sm); background: ${bgColor}; color: white; 
                    border-radius: var(--radius-sm); text-align: center; font-weight: 600; 
                    cursor: pointer; transition: all var(--transition-base);">
          ${index + 1}
        </div>
      `;
    }).join('');
  }

  selectAnswer(optionIndex) {
    this.userAnswers[this.currentQuestionIndex] = optionIndex;
    this.renderQuestion();
    this.renderPalette();
  }

  // Update time tracking when switching questions
  updateTimeTracking() {
    const now = Date.now();
    const elapsed = Math.round((now - this.lastQuestionTime) / 1000);
    this.questionTimers[this.currentQuestionIndex] += elapsed;
    this.lastQuestionTime = now;
  }

  nextQuestion() {
    this.updateTimeTracking();
    if (this.currentQuestionIndex < this.currentTest.questions.length - 1) {
      this.currentQuestionIndex++;
      this.renderQuestion();
      this.renderPalette();
    } else {
      this.showReviewScreen();
    }
  }

  previousQuestion() {
    this.updateTimeTracking();
    if (this.currentQuestionIndex > 0) {
      this.currentQuestionIndex--;
      this.renderQuestion();
      this.renderPalette();
    }
  }

  goToQuestion(index) {
    this.updateTimeTracking();
    this.currentQuestionIndex = index;
    this.renderQuestion();
    this.renderPalette();
  }

  startTimer() {
    let timeRemaining = this.currentTest.timeLimit;

    this.timerInterval = setInterval(() => {
      timeRemaining--;

      const minutes = Math.floor(timeRemaining / 60);
      const seconds = timeRemaining % 60;
      const timerElement = document.getElementById('testTimer');

      if (timerElement) {
        timerElement.textContent = `${minutes.toString().padStart(2, '0')}:${seconds.toString().padStart(2, '0')}`;

        if (timeRemaining <= 60) {
          timerElement.style.color = 'var(--danger)';
        }
      }

      if (timeRemaining <= 0) {
        this.submitTest(true);
      }
    }, 1000);
  }

  showReviewScreen() {
    const answeredCount = this.userAnswers.filter(a => a !== null).length;
    const unansweredCount = this.userAnswers.length - answeredCount;

    if (unansweredCount > 0) {
      this.showConfirmModal(
        `You have ${unansweredCount} unanswered questions. Do you want to review them before submitting?`,
        () => this.submitTest(true)
      );
    } else {
      this.submitTest();
    }
  }

  async submitTest(force = false) {
    if (!force) {
      this.showConfirmModal(
        'Are you sure you want to submit the test? You cannot change answers after submission.',
        () => this.submitTest(true)
      );
      return;
    }

    clearInterval(this.timerInterval);
    this.updateTimeTracking(); // Track final question time

    try {
      apiClient.showLoading(document.getElementById('testInterface'));

      // Prepare payload for API
      const answers = this.currentTest.questions.map((q, index) => ({
        question_id: q.id,
        user_answer: this.userAnswers[index],
        time_taken_seconds: this.questionTimers[index] || 0,
        marked_for_review: false
      }));

      const response = await apiClient.post(API_CONFIG.ENDPOINTS.TESTS.SUBMIT(this.currentTest.id), {
        answers: answers
      });

      const resultData = response.data;

      // Enhance results with question data for display
      const results = this.currentTest.questions.map((q, index) => ({
        question: q,
        userAnswer: this.userAnswers[index],
        correctAnswer: q.correct,
        isCorrect: this.userAnswers[index] === q.correct
      }));

      this.showResults(results, {
        correctAnswers: resultData.correct_answers,
        wrongAnswers: resultData.wrong_answers,
        unanswered: resultData.unanswered,
        totalMarks: resultData.total_marks,
        percentage: resultData.percentage
      });

      // Update local progress stats via API call or just refresh the dashboard when user returns
      // ProgressTracker updates automatically on dashboard load

    } catch (error) {
      console.error('Failed to submit test:', error);
      apiClient.showError('Failed to submit test. Please check connection and try again.');
      // Don't close test if failed
    }
  }

  showResults(results, stats) {
    const testInterface = document.getElementById('testInterface');

    testInterface.innerHTML = `
      <div class="container" style="padding: var(--spacing-2xl) var(--spacing-lg); max-width: 900px;">
        <div class="card text-center" style="margin-bottom: var(--spacing-xl);">
          <h1>🎉 Test Completed!</h1>
          <p style="font-size: 1.2rem; margin: var(--spacing-lg) 0;">
            ${stats.percentage >= 75 ? 'Excellent Performance!' : stats.percentage >= 50 ? 'Good Effort!' : 'Keep Practicing!'}
          </p>
          
          <div class="grid grid-4" style="margin: var(--spacing-xl) 0;">
            <div>
              <div style="font-size: 2.5rem; font-weight: 800; color: var(--success);">${stats.correctAnswers}</div>
              <div style="color: var(--text-tertiary);">Correct</div>
            </div>
            <div>
              <div style="font-size: 2.5rem; font-weight: 800; color: var(--danger);">${stats.wrongAnswers}</div>
              <div style="color: var(--text-tertiary);">Wrong</div>
            </div>
            <div>
              <div style="font-size: 2.5rem; font-weight: 800; color: var(--warning);">${stats.unanswered}</div>
              <div style="color: var(--text-tertiary);">Unanswered</div>
            </div>
            <div>
              <div style="font-size: 2.5rem; font-weight: 800; background: var(--gradient-primary); -webkit-background-clip: text; -webkit-text-fill-color: transparent;">${stats.percentage.toFixed(2)}%</div>
              <div style="color: var(--text-tertiary);">Score</div>
            </div>
          </div>
          
          <div style="font-size: 1.5rem; margin: var(--spacing-lg) 0;">
            Total Marks: <span style="font-weight: 700;">${stats.totalMarks}</span>
          </div>
        </div>

        <h2 style="margin-bottom: var(--spacing-lg);">Answer Key & Explanations</h2>
        
        ${results.map((result, index) => `
          <div class="card card-compact" style="margin-bottom: var(--spacing-md); border-left: 4px solid ${result.isCorrect ? 'var(--success)' : result.userAnswer === null ? 'var(--warning)' : 'var(--danger)'};">
            <div style="display: flex; justify-content: space-between; align-items: start; margin-bottom: var(--spacing-md);">
              <h4>Q${index + 1}. ${result.question.question}</h4>
              <span class="badge ${result.isCorrect ? 'badge-success' : result.userAnswer === null ? 'badge-warning' : 'badge-primary'}">
                ${result.isCorrect ? '✓ Correct' : result.userAnswer === null ? '⚠ Not Answered' : '✗ Wrong'}
              </span>
            </div>
            
            <div style="margin-bottom: var(--spacing-sm);">
              ${result.userAnswer !== null ? `
                <div style="color: ${result.isCorrect ? 'var(--success)' : 'var(--danger)'}; margin-bottom: var(--spacing-xs);">
                  <strong>Your Answer:</strong> ${result.question.options[result.userAnswer]}
                </div>
              ` : ''}
              <div style="color: var(--success);">
                <strong>Correct Answer:</strong> ${result.question.options[result.correctAnswer]}
              </div>
            </div>
            
            <div style="padding: var(--spacing-md); background: var(--bg-secondary); border-radius: var(--radius-md); font-size: 0.9rem;">
              <strong>💡 Explanation:</strong> ${result.question.explanation}
            </div>
          </div>
        `).join('')}

        <div style="text-align: center; margin-top: var(--spacing-2xl);">
          <button class="btn btn-primary btn-lg" onclick="testEngine.closeResults()">Back to Dashboard</button>
        </div>
      </div>
    `;
  }

  saveTestResult(result) {
    // Deprecated in favor of API storage
  }

  resetTestState() {
    this.currentTest = null;
    this.currentQuestionIndex = 0;
    this.userAnswers = [];
    this.startTime = null;
    if (this.timerInterval) {
      clearInterval(this.timerInterval);
      this.timerInterval = null;
    }
  }

  exitTest() {
    this.showConfirmModal(
      'Are you sure you want to exit? Your progress will be lost.',
      () => {
        this.resetTestState();
        document.getElementById('testInterface').style.display = 'none';

        // Show dashboard again
        if (window.app) {
          document.querySelector('.main').style.display = 'block';
          document.querySelector('.header').style.display = 'block';
        }
        document.body.style.overflow = '';
      }
    );
  }

  closeResults() {
    this.resetTestState();
    document.getElementById('testInterface').style.display = 'none';
    document.body.style.overflow = '';

    // Show dashboard again
    if (window.app) {
      document.querySelector('.main').style.display = 'block';
      document.querySelector('.header').style.display = 'block';

      // Update dashboard stats
      app.updateDashboard();
    }
  }
}

// Global test engine instance
var testEngine = new TestEngine();
window.testEngine = testEngine;
