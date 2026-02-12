// AI Interview Module - Handles mock interview functionality

class AIInterview {
  constructor() {
    this.currentInterview = null;
    this.conversationHistory = [];
    this.currentQuestionIndex = 0;
    this.startTime = null;
    this.timerInterval = null;
  }

  startInterview(config) {
    console.log('[AIInterview] Starting interview with config:', config);
    this.conversationHistory = [];
    this.currentQuestionIndex = 0;
    this.startTime = Date.now();

    const questions = selectInterviewQuestions(config.type, config.duration);

    this.currentInterview = {
      config: config,
      questions: questions,
      responses: [],
      evaluations: []
    };

    this.renderInterviewInterface();
    this.startTimer(config.duration);
    this.sendGreeting();
  }

  renderInterviewInterface() {
    const interviewInterface = document.getElementById('interviewInterface');
    interviewInterface.style.display = 'block';

    interviewInterface.innerHTML = `
      <div style="background: var(--glass-bg); backdrop-filter: blur(20px); border-bottom: 1px solid var(--glass-border); position: sticky; top: 0; z-index: 100;">
        <div class="container">
          <div style="display: flex; justify-content: space-between; align-items: center; padding: var(--spacing-md) 0;">
            <div>
              <h3 style="margin: 0;">🎙️ AI Mock Interview</h3>
              <p style="margin: 0; font-size: 0.9rem; color: var(--text-tertiary);">
                ${this.currentInterview.config.type.replace('-', ' ').toUpperCase()} Interview
              </p>
            </div>
            <div style="display: flex; gap: var(--spacing-lg); align-items: center;">
              <div style="text-align: center;">
                <div style="font-size: 0.85rem; color: var(--text-tertiary);">Time Remaining</div>
                <div id="interviewTimer" style="font-size: 1.5rem; font-weight: 700; color: var(--primary);"></div>
              </div>
              <button class="btn btn-secondary" onclick="aiInterview.endInterview()">End Interview</button>
            </div>
          </div>
        </div>
      </div>

      <div class="container" style="padding: var(--spacing-2xl) var(--spacing-lg); max-width: 1000px; margin: 0 auto;">
        <div style="display: grid; gap: var(--spacing-lg);">
          <!-- Chat Container -->
          <div class="card" style="min-height: 500px; max-height: 600px; overflow-y: auto; padding: var(--spacing-xl);" id="chatContainer">
            <div id="chatMessages"></div>
          </div>

          <!-- Input Area -->
          <div class="card card-compact">
            <div style="display: flex; gap: var(--spacing-md);">
              <textarea 
                id="userResponse" 
                class="form-textarea" 
                placeholder="Type your response here..."
                rows="3"
                style="flex: 1; margin: 0;"
                onkeydown="if(event.key === 'Enter' && event.ctrlKey) aiInterview.sendResponse()"
              ></textarea>
              <button class="btn btn-primary" onclick="aiInterview.sendResponse()" style="align-self: flex-end;">
                Send →
              </button>
            </div>
            <p style="font-size: 0.85rem; color: var(--text-tertiary); margin: var(--spacing-sm) 0 0 0;">
              Press Ctrl+Enter to send
            </p>
          </div>

          <!-- Progress Indicator -->
          <div class="card card-compact">
            <div style="display: flex; justify-content: space-between; margin-bottom: var(--spacing-sm);">
              <span style="font-weight: 600;">Progress</span>
              <span>${this.currentQuestionIndex} / ${this.currentInterview.questions.length} questions</span>
            </div>
            <div class="progress-bar">
              <div class="progress-fill" id="interviewProgress" style="width: 0%"></div>
            </div>
          </div>
        </div>
      </div>
    `;
  }

  sendGreeting() {
    const greeting = getGreeting();
    this.addMessage('ai', greeting);

    setTimeout(() => {
      this.askNextQuestion();
    }, 1500);
  }

  askNextQuestion() {
    if (this.currentQuestionIndex >= this.currentInterview.questions.length) {
      this.concludeInterview();
      return;
    }

    const question = this.currentInterview.questions[this.currentQuestionIndex];
    this.addMessage('ai', question.question);
    this.updateProgress();
  }

  async sendResponse() {
    const responseInput = document.getElementById('userResponse');
    const responseText = responseInput.value.trim();

    if (!responseText) {
      apiClient.showError('Please type your response before sending.');
      return;
    }

    this.addMessage('user', responseText);
    responseInput.value = '';

    // Add to history
    this.currentInterview.responses.push({
      role: 'user',
      content: responseText
    });

    // Show loading state
    const loadingId = this.addLoadingMessage();

    try {
      const apiPayload = {
        message: responseText,
        history: this.currentInterview.responses,
        context: {
          type: this.currentInterview.config.type || 'general',
          duration: parseInt(this.currentInterview.config.duration) || 10
        }
      };

      const result = await apiClient.post(API_CONFIG.ENDPOINTS.INTERVIEW.CHAT, apiPayload);

      // Remove loading
      this.removeLoadingMessage(loadingId);

      if (result.data) {
        const aiResponse = result.data.message;
        this.addMessage('ai', aiResponse);

        // Add AI response to history
        this.currentInterview.responses.push({
          role: 'model',
          content: aiResponse
        });

        this.currentQuestionIndex++;
        this.updateProgress();

        // Check termination condition (simple length check for now, backend could decide)
        if (this.currentInterview.responses.length >= 10 && this.currentInterview.config.duration <= 10) {
          // logic to end interview if desired
        }
      }

    } catch (error) {
      this.removeLoadingMessage(loadingId);
      console.error('AI Interview Error:', error);
      apiClient.showError('Failed to get AI response. Please try again.');
    }
  }

  addLoadingMessage() {
    const id = 'loading-' + Date.now();
    const chatMessages = document.getElementById('chatMessages');
    const div = document.createElement('div');
    div.id = id;
    div.style.cssText = "display: flex; gap: 1rem; margin-bottom: 1rem;";
    div.innerHTML = `
            <div style="width: 40px; height: 40px; background: var(--gradient-primary); border-radius: 50%; display: flex; align-items: center; justify-content: center;">🤖</div>
            <div style="background: var(--bg-secondary); padding: 1rem; border-radius: 12px; color: var(--text-tertiary);">
                Thinking...
            </div>
        `;
    chatMessages.appendChild(div);
    chatMessages.scrollTop = chatMessages.scrollHeight;
    return id;
  }

  removeLoadingMessage(id) {
    const el = document.getElementById(id);
    if (el) el.remove();
  }

  // Legacy method - kept empty or used for local fallbacks if needed
  provideFeedback(response) { }


  evaluateResponse(response) {
    const wordCount = response.split(/\s+/).length;
    const hasExamples = /example|instance|case|situation|experience/.test(response.toLowerCase());
    const isStructured = /first|second|third|firstly|secondly|however|therefore|because/.test(response.toLowerCase());

    let quality = 'average';
    let primaryMetric = 'clarity';

    if (wordCount < 20) {
      quality = 'needsWork';
      primaryMetric = 'clarity';
    } else if (wordCount > 50 && (hasExamples || isStructured)) {
      quality = 'excellent';
      primaryMetric = 'knowledge';
    } else if (wordCount > 30 && hasExamples) {
      quality = 'good';
      primaryMetric = 'relevance';
    } else {
      quality = 'average';
      primaryMetric = 'confidence';
    }

    return { quality, primaryMetric, wordCount };
  }

  addMessage(sender, message) {
    const chatMessages = document.getElementById('chatMessages');
    const messageDiv = document.createElement('div');

    messageDiv.style.cssText = `
      display: flex;
      gap: var(--spacing-md);
      margin-bottom: var(--spacing-lg);
      ${sender === 'user' ? 'flex-direction: row-reverse;' : ''}
      animation: slideInUp var(--transition-base);
    `;

    const avatar = sender === 'ai'
      ? `<div style="width: 40px; height: 40px; background: var(--gradient-primary); border-radius: 50%; display: flex; align-items: center; justify-content: center; font-size: 1.2rem; flex-shrink: 0;">🤖</div>`
      : `<div style="width: 40px; height: 40px; background: var(--gradient-success); border-radius: 50%; display: flex; align-items: center; justify-content: center; font-size: 1.2rem; flex-shrink: 0;">👤</div>`;

    const messageBubble = `
      <div style="
        background: ${sender === 'ai' ? 'var(--bg-secondary)' : 'var(--primary)'};
        color: ${sender === 'ai' ? 'var(--text-primary)' : 'white'};
        padding: var(--spacing-md);
        border-radius: var(--radius-md);
        max-width: 70%;
        ${sender === 'user' ? 'border-bottom-right-radius: 4px;' : 'border-bottom-left-radius: 4px;'}
      ">
        ${message}
      </div>
    `;

    messageDiv.innerHTML = avatar + messageBubble;
    chatMessages.appendChild(messageDiv);

    // Scroll to bottom
    const chatContainer = document.getElementById('chatContainer');
    chatContainer.scrollTop = chatContainer.scrollHeight;
  }

  updateProgress() {
    const progressBar = document.getElementById('interviewProgress');
    const progress = (this.currentQuestionIndex / this.currentInterview.questions.length) * 100;
    progressBar.style.width = `${progress}%`;
  }

  startTimer(duration) {
    let timeRemaining = duration * 60; // Convert to seconds

    this.timerInterval = setInterval(() => {
      timeRemaining--;

      const minutes = Math.floor(timeRemaining / 60);
      const seconds = timeRemaining % 60;
      const timerElement = document.getElementById('interviewTimer');

      if (timerElement) {
        timerElement.textContent = `${minutes.toString().padStart(2, '0')}:${seconds.toString().padStart(2, '0')}`;

        if (timeRemaining <= 60) {
          timerElement.style.color = 'var(--danger)';
        }
      }

      if (timeRemaining <= 0) {
        this.concludeInterview(true);
      }
    }, 1000);
  }

  concludeInterview(timeUp = false) {
    clearInterval(this.timerInterval);

    const closingStatement = timeUp
      ? "Time's up! Thank you for participating in this mock interview session."
      : getClosingStatement();

    this.addMessage('ai', closingStatement);

    setTimeout(() => {
      this.showInterviewReport();
    }, 2000);
  }

  showInterviewReport() {
    const evaluations = this.currentInterview.evaluations;
    const avgQuality = this.calculateAverageQuality(evaluations);
    const duration = Math.floor((Date.now() - this.startTime) / 60000);

    // Save interview result
    this.saveInterviewResult({
      type: this.currentInterview.config.type,
      questionsAnswered: this.currentInterview.responses.length,
      averageQuality: avgQuality,
      duration: duration,
      timestamp: new Date().toISOString()
    });

    const chatContainer = document.getElementById('chatContainer');
    chatContainer.innerHTML = `
      <div style="text-align: center; padding: var(--spacing-2xl);">
        <h2 style="margin-bottom: var(--spacing-xl);">📊 Interview Performance Report</h2>
        
        <div class="grid grid-3" style="margin-bottom: var(--spacing-2xl);">
          <div class="stat-card">
            <div class="stat-label">Questions Answered</div>
            <div class="stat-value">${this.currentInterview.responses.length}</div>
          </div>
          <div class="stat-card success">
            <div class="stat-label">Duration</div>
            <div class="stat-value">${duration}</div>
            <div style="font-size: 0.9rem; color: var(--text-tertiary);">minutes</div>
          </div>
          <div class="stat-card">
            <div class="stat-label">Overall Rating</div>
            <div class="stat-value">${this.getPerformanceEmoji(avgQuality)}</div>
            <div style="font-size: 0.9rem; color: var(--text-tertiary);">${avgQuality}</div>
          </div>
        </div>

        <div style="text-align: left; margin-bottom: var(--spacing-xl);">
          <h3 style="margin-bottom: var(--spacing-md);">💡 Key Strengths & Areas for Improvement</h3>
          <div style="background: var(--bg-secondary); padding: var(--spacing-lg); border-radius: var(--radius-md);">
            ${this.generateInsights(evaluations)}
          </div>
        </div>

        <div style="text-align: left;">
          <h3 style="margin-bottom: var(--spacing-md);">🎯 Recommendations</h3>
          <ul style="list-style-position: inside; color: var(--text-secondary);">
            <li class="mb-sm">Practice structuring your answers with clear introduction, body, and conclusion</li>
            <li class="mb-sm">Include specific examples from your experience to strengthen your responses</li>
            <li class="mb-sm">Stay updated with current affairs relevant to your field</li>
            <li class="mb-sm">Work on maintaining confident body language and voice modulation</li>
            <li class="mb-sm">Take more mock interviews to build comfort with the format</li>
          </ul>
        </div>

        <button class="btn btn-primary btn-lg" onclick="aiInterview.exitInterview()" style="margin-top: var(--spacing-2xl);">
          Back to Dashboard
        </button>
      </div>
    `;
  }

  calculateAverageQuality(evaluations) {
    if (evaluations.length === 0) return 'Good';

    const qualityMap = { needsWork: 1, average: 2, good: 3, excellent: 4 };
    const reverseMap = ['', 'Needs Work', 'Average', 'Good', 'Excellent'];

    const avgScore = evaluations.reduce((sum, e) => sum + qualityMap[e.quality], 0) / evaluations.length;
    return reverseMap[Math.round(avgScore)];
  }

  getPerformanceEmoji(quality) {
    const emojiMap = {
      'Excellent': '🌟',
      'Good': '👍',
      'Average': '👌',
      'Needs Work': '📈'
    };
    return emojiMap[quality] || '👌';
  }

  generateInsights(evaluations) {
    const metrics = evaluations.flatMap(e => e.primaryMetric);
    const metricCounts = metrics.reduce((acc, m) => {
      acc[m] = (acc[m] || 0) + 1;
      return acc;
    }, {});

    const topMetric = Object.keys(metricCounts).reduce((a, b) => metricCounts[a] > metricCounts[b] ? a : b, '');

    return `
      <p style="margin-bottom: var(--spacing-sm);">
        <strong>✓ Strengths:</strong> You demonstrated good effort in answering all questions and maintained engagement throughout the interview.
      </p>
      <p style="margin-bottom: 0;">
        <strong>↑ Areas to Improve:</strong> Focus on improving your ${topMetric}. Practice answering questions with more depth and structure.
      </p>
    `;
  }

  saveInterviewResult(result) {
    const existingResults = JSON.parse(localStorage.getItem('interviewResults') || '[]');
    existingResults.push(result);
    localStorage.setItem('interviewResults', JSON.stringify(existingResults));

    // Update stats
    const stats = JSON.parse(localStorage.getItem('userStats') || '{}');
    stats.interviewsCompleted = (stats.interviewsCompleted || 0) + 1;
    localStorage.setItem('userStats', JSON.stringify(stats));
  }

  endInterview() {
    if (confirm('Are you sure you want to end the interview? Your progress will be saved.')) {
      this.concludeInterview();
    }
  }

  exitInterview() {
    if (this.timerInterval) {
      clearInterval(this.timerInterval);
    }
    document.getElementById('interviewInterface').style.display = 'none';
    location.reload();
  }
}

// Helper function to select questions based on type and duration
function selectInterviewQuestions(type, duration) {
  const commonQuestions = [
    { id: 'intro', question: "Tell me about yourself and your background." },
    { id: 'strength', question: "What are your key strengths and weaknesses?" }
  ];

  const typeSpecificQuestions = {
    'upsc': [
      { id: 'upsc_1', question: "Why do you want to join the Civil Services?" },
      { id: 'upsc_2', question: "What acts as your motivation for this rigorous preparation?" },
      { id: 'upsc_3', question: "Discuss a current social issue that concerns you." }
    ],
    'ssc': [
      { id: 'ssc_1', question: "How do you handle pressure and deadlines?" },
      { id: 'ssc_2', question: "Why SSC CGL specifically?" }
    ],
    'banking': [
      { id: 'bank_1', question: "Why do you want to join the Banking sector?" },
      { id: 'bank_2', question: "How would you handle a difficult customer?" }
    ],
    'defense': [
      { id: 'def_1', question: "Why do you want to join the Defense Forces?" },
      { id: 'def_2', question: "What does discipline mean to you?" }
    ],
    'general': [
      { id: 'gen_1', question: "Where do you see yourself in 5 years?" },
      { id: 'gen_2', question: "Describe a challenge you overcame." }
    ]
  };

  // Select questions based on type (default to general if not found)
  // Clean up type string (e.g., 'upsc-cse' -> 'upsc')
  const cleanType = (type || 'general').split('-')[0].toLowerCase();

  let selectedQuestions = [...commonQuestions];

  if (typeSpecificQuestions[cleanType]) {
    selectedQuestions = [...selectedQuestions, ...typeSpecificQuestions[cleanType]];
  } else {
    selectedQuestions = [...selectedQuestions, ...typeSpecificQuestions['general']];
  }

  // Adjust count based on duration (approx 2 mins per question)
  const questionCount = Math.floor(duration / 2);

  // If we need more questions, add some generic ones or repeat (for now just slice if too many)
  return selectedQuestions.slice(0, questionCount);
}

function getGreeting() {
  const greetings = [
    "Hello! I'm your AI interviewer today. Let's get started.",
    "Welcome to the mock interview session. I'm ready when you are.",
    "Hi there! I'm here to help you practice. Let's begin."
  ];
  return greetings[Math.floor(Math.random() * greetings.length)];
}

function getClosingStatement() {
  return "That concludes our interview session. Thank you for your responses! Generating your performance report now...";
}

// Global AI interview instance
// window.aiInterview = new AIInterview(); <- No, actually just new AIInterview(); but assigned to window for clarity and availability in other scripts
window.aiInterview = new AIInterview();
