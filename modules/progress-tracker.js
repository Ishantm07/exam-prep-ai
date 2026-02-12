// Progress Tracker Module - Handles user progress and analytics

class ProgressTracker {
  constructor() {
    this.stats = null;
  }

  async initialize() {
    await this.updateDashboard();
  }

  async updateDashboard() {
    try {
      // Attempt to update UI elements if they exist
      const elements = {
        tests: document.getElementById('testsCompleted'),
        score: document.getElementById('avgScore'),
        streak: document.getElementById('studyStreak'),
        interviews: document.getElementById('interviewsCompleted')
      };

      // Only fetch if elements exist (dashboard view)
      if (!elements.tests && !document.getElementById('recentActivity')) return;

      const response = await apiClient.get(API_CONFIG.ENDPOINTS.PROGRESS.DASHBOARD);
      this.stats = response.data;

      if (elements.tests) elements.tests.textContent = this.stats.tests_completed || 0;
      if (elements.score) elements.score.textContent = `${(this.stats.average_score || 0).toFixed(1)}%`;
      if (elements.streak) elements.streak.textContent = this.stats.current_streak || 0;
      // Interviews not yet fully implemented in backend stats, placeholder
      if (elements.interviews) elements.interviews.textContent = 0;

      this.updateRecentActivity(this.stats.recent_activity || []);

    } catch (error) {
      console.error('Failed to update dashboard:', error);
    }
  }

  updateRecentActivity(activities) {
    const activityContainer = document.getElementById('recentActivity');
    if (!activityContainer) return;

    if (!activities || activities.length === 0) {
      activityContainer.innerHTML = `
                <p style="text-align: center; color: var(--text-tertiary); padding: var(--spacing-xl);">
                No recent activity. Start your preparation journey today!
                </p>
            `;
      return;
    }

    activityContainer.innerHTML = activities.map(activity => {
      const date = new Date(activity.created_at);
      const dateStr = date.toLocaleDateString('en-US', { month: 'short', day: 'numeric' });

      // Currently assuming mostly tests
      return `
                <div style="display: flex; justify-content: space-between; align-items: center; padding: var(--spacing-md); background: var(--bg-secondary); border-radius: var(--radius-md); margin-bottom: var(--spacing-sm);">
                    <div style="display: flex; align-items: center; gap: var(--spacing-md);">
                        <div style="width: 40px; height: 40px; background: var(--gradient-primary); border-radius: 50%; display: flex; align-items: center; justify-content: center;">📝</div>
                        <div>
                            <div style="font-weight: 600;">Test Completed</div>
                            <div style="font-size: 0.85rem; color: var(--text-tertiary);">${activity.exam_category || 'Exam'} - ${activity.subject || 'General'}</div>
                        </div>
                    </div>
                    <div style="text-align: right;">
                        <div style="font-weight: 700; color: ${activity.score_percentage >= 50 ? 'var(--success)' : 'var(--danger)'};">
                            ${(activity.score_percentage || 0).toFixed(1)}%
                        </div>
                        <div style="font-size: 0.75rem; color: var(--text-tertiary);">${dateStr}</div>
                    </div>
                </div>
            `;
    }).join('');
  }

  async renderProgressPage() {
    const container = document.getElementById('subjectProgress');
    if (!container) return; // Not on progress page

    apiClient.showLoading(container);

    try {
      // Fetch comprehensive stats
      const [dashboardCommon, performanceResp, achievementsResp] = await Promise.all([
        apiClient.get(API_CONFIG.ENDPOINTS.PROGRESS.DASHBOARD),
        apiClient.get(API_CONFIG.ENDPOINTS.PROGRESS.SUBJECTS),
        apiClient.get(API_CONFIG.ENDPOINTS.PROGRESS.ACHIEVEMENTS)
      ]);

      const dashboard = dashboardCommon.data;
      const performance = performanceResp.data; // List of subject stats
      const achievements = achievementsResp.data;

      // Update user stats summary
      const testsCompleted = dashboard.tests_completed || 0;
      const avgScore = dashboard.average_score || 0;

      // Update overall progress bar (simple gamification: 10 tests = 100% for now)
      const overallProgress = Math.min((testsCompleted * 10), 100);
      const progressEl = document.getElementById('overallProgress');
      const barEl = document.getElementById('overallProgressBar');

      if (progressEl) progressEl.textContent = `${overallProgress}%`;
      if (barEl) barEl.style.width = `${overallProgress}%`;

      // Render Subject Progress
      this.renderSubjectProgress(performance);

      // Render Achievements
      this.renderAchievements(achievements);

      // Render Performance Trends
      // Reuse recent activity from dashboard for trends table
      this.renderPerformanceTrends(dashboard.recent_activity || []);

      // Render Daily Activity Chart
      this.renderDailyActivity(dashboard.daily_activity || []);

      apiClient.hideLoading(container);

    } catch (error) {
      console.error('Failed to load progress page:', error);
      apiClient.hideLoading(container);
      container.innerHTML = `<div class="error">Failed to load progress data</div>`;
    }
  }

  renderSubjectProgress(performanceData) {
    const container = document.getElementById('subjectProgress');
    if (!container) return;

    if (!performanceData || performanceData.length === 0) {
      container.innerHTML = `
                <p style="text-align: center; color: var(--text-tertiary); padding: var(--spacing-md);">
                Complete tests to see subject-wise progress
                </p>
            `;
      return;
    }

    container.innerHTML = performanceData.map(data => `
            <div style="margin-bottom: var(--spacing-lg);">
                <div style="display: flex; justify-content: space-between; margin-bottom: var(--spacing-xs);">
                    <span style="font-weight: 600;">${data.subject_name}</span>
                    <span>${(data.average_score || 0).toFixed(1)}%</span>
                </div>
                <div class="progress-bar">
                    <div class="progress-fill" style="width: ${data.average_score || 0}%"></div>
                </div>
                <div style="font-size: 0.85rem; color: var(--text-tertiary); margin-top: var(--spacing-xs);">
                    ${data.tests_taken} test${data.tests_taken !== 1 ? 's' : ''} completed
                </div>
            </div>
        `).join('');
  }

  renderAchievements(achievements) {
    const container = document.getElementById('achievements');
    if (!container) return;

    if (!achievements || achievements.length === 0) {
      container.innerHTML = `
                <p style="text-align: center; color: var(--text-tertiary); padding: var(--spacing-xl);">
                Complete tests and keep your streak up to earn achievements!
                </p>
            `;
      return;
    }

    container.innerHTML = `
            <div style="display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: var(--spacing-md);">
                ${achievements.map(ach => `
                <div style="text-align: center; padding: var(--spacing-md); background: var(--bg-secondary); border-radius: var(--radius-md); border: 1px solid var(--primary);">
                    <div style="font-size: 3rem; margin-bottom: var(--spacing-sm);">${ach.icon_url || '🏆'}</div>
                    <div style="font-weight: 600; font-size: 0.9rem;">${ach.title}</div>
                    <div style="font-size: 0.75rem; color: var(--text-tertiary);">${ach.description}</div>
                    <div style="font-size: 0.7rem; color: var(--text-secondary); margin-top: 4px;">Earned: ${new Date(ach.earned_at).toLocaleDateString()}</div>
                </div>
                `).join('')}
            </div>
        `;
  }

  renderPerformanceTrends(recentActivity) {
    const container = document.getElementById('performanceTrends');
    if (!container) return;

    // Filter valid test results and sort by date descending
    const results = recentActivity.slice(0, 10);

    if (results.length === 0) {
      container.innerHTML = `
                <p style="text-align: center; color: var(--text-tertiary); padding: var(--spacing-xl);">
                Complete tests to see performance trends
                </p>
            `;
      return;
    }

    container.innerHTML = `
            <div style="overflow-x: auto;">
                <table style="width: 100%; border-collapse: collapse;">
                <thead>
                    <tr style="border-bottom: 2px solid var(--border-color);">
                    <th style="padding: var(--spacing-sm); text-align: left;">Date</th>
                    <th style="padding: var(--spacing-sm); text-align: left;">Exam</th>
                    <th style="padding: var(--spacing-sm); text-align: left;">Subject</th>
                    <th style="padding: var(--spacing-sm); text-align: right;">Score</th>
                    </tr>
                </thead>
                <tbody>
                    ${results.map(result => {
      const date = new Date(result.created_at).toLocaleDateString();
      return `
                        <tr style="border-bottom: 1px solid var(--border-color);">
                        <td style="padding: var(--spacing-sm);">${date}</td>
                        <td style="padding: var(--spacing-sm);">${result.exam_category || '-'}</td>
                        <td style="padding: var(--spacing-sm);">${result.subject || '-'}</td>
                        <td style="padding: var(--spacing-sm); text-align: right;">
                            <span style="font-weight: 700; color: ${result.score_percentage >= 75 ? 'var(--success)' : result.score_percentage >= 50 ? 'var(--warning)' : 'var(--danger)'};">
                            ${(result.score_percentage || 0).toFixed(1)}%
                            </span>
                        </td>
                        </tr>
                    `;
    }).join('')}
                </tbody>
                </table>
            </div>
        `;
  }

  renderDailyActivity(dailyStats) {
    const container = document.getElementById('dailyActivityChart');
    if (!container) return;

    if (!dailyStats || dailyStats.length === 0) {
      container.innerHTML = `
                <div style="text-align: center; color: var(--text-tertiary); padding: var(--spacing-xl);">
                  No daily activity recorded yet.
                </div>
            `;
      return;
    }

    // Find max count for scaling
    const counts = dailyStats.map(d => d.count);
    const maxCount = Math.max(...counts, 1); // Avoid div by zero

    const barsHtml = dailyStats.map(stat => {
      const heightPercent = (stat.count / maxCount) * 100;
      // Parse date "YYYY-MM-DD"
      const dateParts = stat.date.split('-');
      const dateObj = new Date(dateParts[0], dateParts[1] - 1, dateParts[2]);
      const dateStr = dateObj.toLocaleDateString(undefined, { day: 'numeric', month: 'short' });

      return `
                    <div style="flex: 1; min-width: 30px; display: flex; flex-direction: column; align-items: center; gap: 4px;">
                        <div style="width: 100%; display: flex; align-items: flex-end; height: 100%;">
                             <div style="width: 100%; height: ${heightPercent}%; background: var(--gradient-primary); border-radius: 4px; min-height: 4px; transition: height 0.3s ease;" title="${stat.count} tests on ${dateStr}"></div>
                        </div>
                        <div style="font-size: 0.7rem; color: var(--text-tertiary); white-space: nowrap; transform: rotate(-45deg); margin-top: 4px;">${dateStr}</div>
                    </div>
                    `;
    }).join('');

    container.innerHTML = `
            <div style="display: flex; align-items: flex-end; gap: 8px; height: 200px; padding: var(--spacing-md) 0; overflow-x: auto; align-items: stretch;">
                ${barsHtml}
            </div>
        `;
  }
}

// Global progress tracker instance
var progressTracker = new ProgressTracker();
window.progressTracker = progressTracker;
