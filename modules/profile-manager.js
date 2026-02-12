// Profile Manager - Handles User Profile Data
class ProfileManager {
    constructor() {
        this.profileData = {
            name: '',
            dob: '',
            education: '',
            goal: '',
            profilePic: ''
        };
    }

    async initialize() {
        this.setupEventListeners();
        await this.loadProfile();
    }

    async loadProfile() {
        try {
            // Fetch from API
            const response = await apiClient.get(API_CONFIG.ENDPOINTS.AUTH.PROFILE);
            const user = response.data;

            if (user) {
                this.profileData = {
                    name: user.full_name || '',
                    email: user.email || '',
                    goal: user.target_exam || '',
                    profilePic: user.profile_picture_url || '',
                    education: user.education_level || '',
                    dob: user.date_of_birth || ''
                };
                this.updateUI();
            }
        } catch (e) {
            console.error('[Profile] Error loading profile:', e);
            // DEBUG: Show actual error in UI
            apiClient.showError(`Profile Error: ${e.message}`);
        }
    }

    setupEventListeners() {
        const form = document.getElementById('profileForm');
        const picInput = document.getElementById('profilePicInput');

        if (form) {
            form.addEventListener('submit', (e) => {
                e.preventDefault();
                this.saveProfile();
            });
        }

        if (picInput) {
            picInput.addEventListener('change', (e) => {
                this.handleImageUpload(e);
            });
        }
    }

    handleImageUpload(event) {
        const file = event.target.files[0];
        if (file) {
            if (file.size > 2 * 1024 * 1024) {
                apiClient.showError('Image size is too large. Please choose an image under 2MB.');
                return;
            }

            const reader = new FileReader();
            reader.onload = (e) => {
                this.profileData.profilePic = e.target.result;
                const picDisplay = document.getElementById('profilePicDisplay');
                if (picDisplay) picDisplay.src = e.target.result;
                // Note: Real implementation might upload the image to a separate endpoint
                // For now we send the base64 string in the profile update (if backend supports large payloads)
            };
            reader.readAsDataURL(file);
        }
    }

    async saveProfile() {
        const nameInput = document.getElementById('profileName');
        const dobInput = document.getElementById('profileDob');
        const eduInput = document.getElementById('profileEducation');
        const goalInput = document.getElementById('profileGoalInput');

        const updates = {
            full_name: nameInput ? nameInput.value : this.profileData.name,
            date_of_birth: dobInput ? dobInput.value : this.profileData.dob,
            education_level: eduInput ? eduInput.value : this.profileData.education,
            target_exam: goalInput ? goalInput.value : this.profileData.goal,
            profile_picture_url: this.profileData.profilePic
        };

        const btn = document.querySelector('#profileForm button[type="submit"]');
        if (btn) {
            btn.innerHTML = '💾 Saving...';
            btn.disabled = true;
        }

        try {
            const response = await apiClient.put(API_CONFIG.ENDPOINTS.AUTH.PROFILE, updates);

            // Update local state with response (source of truth)
            const user = response.data;
            this.profileData = {
                name: user.full_name,
                email: user.email,
                goal: user.target_exam,
                profilePic: user.profile_picture_url,
                education: user.education_level,
                dob: user.date_of_birth
            };

            this.updateUI();
            apiClient.showSuccess('Profile updated successfully!');

        } catch (error) {
            console.error('Failed to update profile:', error);
            apiClient.showError(error.message || 'Failed to update profile');
        } finally {
            if (btn) {
                btn.innerHTML = '💾 Save Profile';
                btn.disabled = false;
            }
        }
    }

    updateUI() {
        // Update Form Fields
        const nameInput = document.getElementById('profileName');
        const dobInput = document.getElementById('profileDob');
        const eduInput = document.getElementById('profileEducation');
        const goalInput = document.getElementById('profileGoalInput');

        // Dashboard/Header displays
        const displayName = document.getElementById('displayName');
        const displayGoal = document.getElementById('displayGoal');
        const picDisplay = document.getElementById('profilePicDisplay');
        const headerName = document.querySelector('.user-profile span'); // Header name

        if (nameInput) nameInput.value = this.profileData.name || '';
        if (dobInput) dobInput.value = this.profileData.dob || '';
        if (eduInput) eduInput.value = this.profileData.education || '';
        if (goalInput) goalInput.value = this.profileData.goal || '';

        // Update Display Section
        if (displayName) displayName.textContent = this.profileData.name || 'Guest User';
        if (displayGoal) displayGoal.textContent = this.profileData.goal ? `Target: ${this.profileData.goal}` : 'No goal set';
        if (picDisplay && this.profileData.profilePic) picDisplay.src = this.profileData.profilePic;

        // Update header name if exists (assumed usage)
        if (headerName) {
            headerName.textContent = this.profileData.name || 'User';
            if (authManager.isPremium()) {
                headerName.innerHTML += ' <span class="badge badge-warning" style="font-size: 0.7rem; vertical-align: middle;">⭐ Premium</span>';
            }
        }
    }

    showUpgradeModal() {
        const modal = document.createElement('div');
        modal.style.cssText = `
            position: fixed; top: 0; left: 0; right: 0; bottom: 0;
            background: rgba(0, 0, 0, 0.8); z-index: 4000;
            display: flex; align-items: center; justify-content: center;
        `;

        modal.innerHTML = `
            <div class="card" style="max-width: 500px; width: 100%; position: relative; animation: slideUp 0.3s ease;">
                <button onclick="this.closest('div[style*=\\'position: fixed\\']').remove()" 
                        style="position: absolute; top: 1rem; right: 1rem; background: none; border: none; font-size: 1.5rem; cursor: pointer; color: var(--text-secondary);">✕</button>
                
                <div style="text-align: center; margin-bottom: 2rem;">
                    <div style="width: 60px; height: 60px; background: rgba(255, 215, 0, 0.2); border-radius: 50%; display: flex; align-items: center; justify-content: center; margin: 0 auto 1rem;">
                        <span style="font-size: 2rem;">👑</span>
                    </div>
                    <h2>Upgrade to Premium</h2>
                    <p style="color: var(--text-secondary);">Unlock unlimited access to all study materials, videos, and AI exams!</p>
                </div>

                <div style="background: var(--bg-secondary); padding: 1rem; border-radius: var(--radius-md); margin-bottom: 1.5rem;">
                    <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 0.5rem;">
                        <strong>Yearly Plan</strong>
                        <span style="color: var(--primary); font-weight: bold;">₹999/year</span>
                    </div>
                    <ul style="list-style: none; padding: 0; margin: 0; font-size: 0.9rem; color: var(--text-secondary);">
                        <li>✓ Unlimited AI Mock Interviews</li>
                        <li>✓ Access to all Premium Notes</li>
                        <li>✓ Exclusive Video Content</li>
                        <li>✓ Performance Analytics</li>
                    </ul>
                </div>

                <form id="paymentForm" onsubmit="profileManager.handleUpgrade(event, this)">
                    <div class="form-group">
                        <label>Card Number (Mock: Any 16 digits)</label>
                        <input type="text" value="4242424242424242" class="form-input" required pattern="[0-9]{16}" placeholder="0000 0000 0000 0000">
                    </div>
                    <div style="display: flex; gap: 1rem;">
                        <div class="form-group" style="flex: 1;">
                            <label>Expiry</label>
                            <input type="text" value="12/28" class="form-input" required placeholder="MM/YY">
                        </div>
                        <div class="form-group" style="flex: 1;">
                            <label>CVV</label>
                            <input type="text" value="123" class="form-input" required placeholder="123">
                        </div>
                    </div>
                    <button type="submit" class="btn btn-primary btn-block" style="margin-top: 1rem;">Pay & Upgrade ₹999</button>
                </form>
            </div>
        `;

        document.body.appendChild(modal);
    }

    async handleUpgrade(event, form) {
        event.preventDefault();
        const submitBtn = form.querySelector('button[type="submit"]');

        try {
            apiClient.showLoading(submitBtn);

            // Mock payment payload
            const payload = {
                card_number: "4242424242424242",
                expiry_date: "12/28",
                cvv: "123",
                plan: "yearly"
            };

            const response = await apiClient.post(API_CONFIG.ENDPOINTS.SUBSCRIPTION.UPGRADE, payload);

            // Success!
            apiClient.showSuccess('🎉 Upgrade Successful! Welcome to Premium.');

            // Update Auth Token & User State
            const { access_token, is_premium } = response.data;
            if (access_token) {
                // Update token in storage
                localStorage.setItem('access_token', access_token);
                // Ideally authService should expose a method to update token only
                // For now, we manually update the current user object
                if (authManager.currentUser) {
                    authManager.currentUser.is_premium = true;
                }
            }

            // Close modal
            form.closest('div[style*="position: fixed"]').remove();

            // Refresh UI to show unlocked content
            this.updateUI();
            if (window.studyMaterialsManager) studyMaterialsManager.renderMaterials();
            if (window.videoPlayer) videoPlayer.renderVideoLibrary();

        } catch (error) {
            console.error('Upgrade failed:', error);
            apiClient.showError(error.message || 'Payment failed. Please try again.');
        } finally {
            apiClient.hideLoading(submitBtn);
        }
    }
}

var profileManager = new ProfileManager();
window.profileManager = profileManager;
