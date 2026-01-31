class EmailVerifier {
    constructor() {
        this.apiUrl = '/api/verify';
        this.history = JSON.parse(localStorage.getItem('emailHistory') || '[]');
        this.init();
    }

    init() {
        this.cacheElements();
        this.bindEvents();
        this.renderHistory();
    }

    cacheElements() {
        this.emailInput = document.getElementById('emailInput');
        this.verifyBtn = document.getElementById('verifyBtn');
        this.loading = document.getElementById('loading');
        this.results = document.getElementById('results');
        this.errorMsg = document.getElementById('errorMsg');
        this.historyList = document.getElementById('historyList');
        
        // Result elements
        this.formatCheck = document.getElementById('formatCheck');
        this.mxCheck = document.getElementById('mxCheck');
        this.disposableCheck = document.getElementById('disposableCheck');
        this.domainCheck = document.getElementById('domainCheck');
        this.domainValue = document.getElementById('domainValue');
        this.overallStatus = document.getElementById('overallStatus');
        this.checkedAt = document.getElementById('checkedAt');
    }

    bindEvents() {
        this.verifyBtn.addEventListener('click', () => this.verify());
        this.emailInput.addEventListener('keypress', (e) => {
            if (e.key === 'Enter') this.verify();
        });
        
        // Real-time validation feedback
        this.emailInput.addEventListener('input', () => {
            this.hideError();
            this.updateInputState();
        });
    }

    updateInputState() {
        const email = this.emailInput.value;
        const isValidFormat = this.isValidFormat(email);
        
        if (email.length > 0) {
            this.emailInput.style.borderColor = isValidFormat ? '#10b981' : '#ef4444';
        } else {
            this.emailInput.style.borderColor = '#334155';
        }
    }

    isValidFormat(email) {
        const regex = /^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$/;
        return regex.test(email) && email.length <= 254;
    }

    async verify() {
        const email = this.emailInput.value.trim();
        
        if (!email) {
            this.showError('Please enter an email address');
            return;
        }

        this.setLoading(true);
        this.hideError();
        this.results.classList.remove('show');

        try {
            const response = await fetch(this.apiUrl, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ email })
            });

            if (!response.ok) {
                throw new Error('Verification failed');
            }

            const data = await response.json();
            this.displayResults(data);
            this.addToHistory(data);
            
        } catch (error) {
            this.showError('Failed to verify email. Please try again.');
            console.error('Verification error:', error);
        } finally {
            this.setLoading(false);
        }
    }

    displayResults(data) {
        // Update individual checks
        this.updateCheck(this.formatCheck, data.is_valid_format, 'Valid', 'Invalid');
        this.updateCheck(this.mxCheck, data.has_mx_record, 'Found', 'Not Found');
        this.updateCheck(this.disposableCheck, !data.is_disposable, 'No', 'Yes', true);
        
        // Update domain
        this.domainValue.textContent = data.domain || '-';
        
        // Update timestamp
        this.checkedAt.textContent = new Date(data.checked_at).toLocaleString();
        
        // Determine overall status
        const isValid = data.is_valid_format && data.has_mx_record && !data.is_disposable;
        const hasWarning = data.is_disposable;
        
        this.overallStatus.innerHTML = '';
        const badge = document.createElement('div');
        badge.className = `status-badge ${isValid ? 'valid' : hasWarning ? 'warning' : 'invalid'}`;
        
        if (isValid) {
            badge.innerHTML = '<i class="fas fa-check"></i><span>Valid Email</span>';
        } else if (hasWarning) {
            badge.innerHTML = '<i class="fas fa-exclamation-triangle"></i><span>Disposable Email</span>';
        } else {
            badge.innerHTML = '<i class="fas fa-times"></i><span>Invalid Email</span>';
        }
        
        this.overallStatus.appendChild(badge);
        
        // Show results with animation
        this.results.classList.add('show');
        this.results.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
    }

    updateCheck(element, isValid, validText, invalidText, invert = false) {
        const status = element.querySelector('.result-status');
        const icon = element.querySelector('.result-icon i');
        
        // Remove all state classes
        element.classList.remove('valid', 'invalid', 'warning');
        
        const finalValid = invert ? !isValid : isValid;
        
        if (finalValid) {
            element.classList.add('valid');
            status.textContent = validText;
            status.style.color = 'var(--success)';
            icon.className = 'fas fa-check-circle';
        } else {
            element.classList.add('invalid');
            status.textContent = invalidText;
            status.style.color = 'var(--error)';
            icon.className = 'fas fa-times-circle';
        }
    }

    addToHistory(data) {
        const item = {
            email: data.email,
            isValid: data.is_valid_format && data.has_mx_record && !data.is_disposable,
            timestamp: data.checked_at
        };
        
        this.history.unshift(item);
        if (this.history.length > 5) this.history.pop();
        
        localStorage.setItem('emailHistory', JSON.stringify(this.history));
        this.renderHistory();
    }

    renderHistory() {
        if (this.history.length === 0) {
            this.historyList.innerHTML = '<div class="history-item" style="justify-content: center; color: var(--text-muted);">No recent verifications</div>';
            return;
        }
        
        this.historyList.innerHTML = this.history.map(item => `
            <div class="history-item">
                <span class="history-email">${this.escapeHtml(item.email)}</span>
                <span class="history-status ${item.isValid ? 'valid' : 'invalid'}">
                    <i class="fas fa-${item.isValid ? 'check' : 'times'}"></i>
                    ${item.isValid ? 'Valid' : 'Invalid'}
                </span>
            </div>
        `).join('');
    }

    setLoading(isLoading) {
        this.verifyBtn.classList.toggle('loading', isLoading);
        this.verifyBtn.innerHTML = isLoading ? 
            '<div class="spinner" style="width: 16px; height: 16px; border-width: 2px;"></div>' : 
            '<span class="btn-text">Verify</span><i class="fas fa-arrow-right"></i>';
        this.loading.classList.toggle('show', isLoading);
    }

    showError(message) {
        this.errorMsg.innerHTML = `<i class="fas fa-exclamation-circle"></i>${message}`;
        this.errorMsg.classList.add('show');
        this.emailInput.focus();
    }

    hideError() {
        this.errorMsg.classList.remove('show');
    }

    escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text;
        return div.innerHTML;
    }
}

// Initialize when DOM is ready
document.addEventListener('DOMContentLoaded', () => {
    new EmailVerifier();
});
