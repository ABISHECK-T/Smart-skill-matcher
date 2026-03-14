// API Base URL
const API_BASE = 'http://localhost:9090';

// ========== Page Navigation ==========
document.addEventListener('DOMContentLoaded', function() {
    checkLogin();
    setupNavigation();
    setupForms();
    loadInternships();
});

function checkLogin() {
    const loggedInUser = localStorage.getItem('loggedInUser');
    const loginPage = document.getElementById('login-page');
    const studentPage = document.getElementById('student-page');
    const internshipPage = document.getElementById('internship-page');
    const dashboardSection = document.querySelector('.dashboard-section');
    const navBtns = document.querySelectorAll('.nav-btn[data-page]');
    const logoutBtn = document.getElementById('logoutBtn');

    if (loggedInUser) {
        loginPage.classList.remove('active');
        studentPage.classList.add('active');
        navBtns.forEach(btn => btn.style.display = 'inline-block');
        logoutBtn.style.display = 'inline-block';
        if (dashboardSection) dashboardSection.style.display = 'block';
    } else {
        loginPage.classList.add('active');
        studentPage.classList.remove('active');
        internshipPage.classList.remove('active');
        navBtns.forEach(btn => btn.style.display = 'none');
        logoutBtn.style.display = 'none';
        if (dashboardSection) dashboardSection.style.display = 'none';
    }
}

function setupNavigation() {
    const navBtns = document.querySelectorAll('.nav-btn');
    const pages = document.querySelectorAll('.page');

    navBtns.forEach(btn => {
        btn.addEventListener('click', function() {
            const pageName = this.getAttribute('data-page');
            
            // Remove active class from all buttons and pages
            navBtns.forEach(b => b.classList.remove('active'));
            pages.forEach(p => p.classList.remove('active'));
            
            // Add active class to clicked button and corresponding page
            this.classList.add('active');
            document.getElementById(`${pageName}-page`).classList.add('active');
        });
    });
}

// ========== Form Setup ==========
function setupForms() {
    const loginForm = document.getElementById('loginForm');
    const studentForm = document.getElementById('studentForm');
    const internshipForm = document.getElementById('internshipForm');
    const dashboardForm = document.getElementById('dashboardForm');
    const logoutBtn = document.getElementById('logoutBtn');

    if (loginForm) {
        loginForm.addEventListener('submit', handleLogin);
    }

    if (studentForm) {
        studentForm.addEventListener('submit', handleStudentRegistration);
    }

    if (internshipForm) {
        internshipForm.addEventListener('submit', handleInternshipCreation);
    }

    if (dashboardForm) {
        dashboardForm.addEventListener('submit', handleDashboardNavigation);
    }

    if (logoutBtn) {
        logoutBtn.addEventListener('click', handleLogout);
    }
}

// ========== Login Handler ==========
function handleLogin(e) {
    e.preventDefault();
    
    const email = document.getElementById('loginEmail').value.trim();
    
    if (!email) {
        showMessage('loginMessage', 'Please enter your email', 'error');
        return;
    }
    
    localStorage.setItem('loggedInUser', email);
    showMessage('loginMessage', '✓ Login successful!', 'success');
    
    setTimeout(() => {
        checkLogin();
        document.getElementById('loginForm').reset();
    }, 500);
}

// ========== Logout Handler ==========
function handleLogout(e) {
    e.preventDefault();
    localStorage.removeItem('loggedInUser');
    checkLogin();
    showMessage('studentMessage', 'Logged out successfully', 'success');
}

// ========== Student Registration Handler ==========
function handleStudentRegistration(e) {
    e.preventDefault();

    const name = document.getElementById('studentName').value.trim();
    const email = document.getElementById('studentEmail').value.trim();
    const district = document.getElementById('studentDistrict').value;
    const skillsInput = document.getElementById('studentSkills').value.trim();
    const cgpa = parseFloat(document.getElementById('studentCGPA').value);

    // Parse skills from comma-separated input
    const skills = skillsInput.split(',').map(skill => skill.trim()).filter(skill => skill);

    if (!name || !email || !district || skills.length === 0 || !cgpa) {
        showMessage('studentMessage', 'Please fill all fields correctly', 'error');
        return;
    }

    const studentData = {
        name: name,
        email: email,
        district: district,
        skills: skills,
        cgpa: cgpa
    };

    // Send POST request to backend
    fetch(`${API_BASE}/register-student`, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify(studentData)
    })
    .then(response => {
        if (!response.ok) {
            throw new Error('Failed to register student');
        }
        return response.json();
    })
    .then(data => {
        showMessage('studentMessage', `✓ ${data.message}`, 'success');
        document.getElementById('studentForm').reset();
    })
    .catch(error => {
        showMessage('studentMessage', 'Error registering student: ' + error.message, 'error');
    });
}

// ========== Internship Creation Handler ==========
function handleInternshipCreation(e) {
    e.preventDefault();

    const companyName = document.getElementById('companyName').value.trim();
    const roleTitle = document.getElementById('roleTitle').value.trim();
    const requiredSkillsInput = document.getElementById('requiredSkills').value.trim();
    const minimumCGPA = parseFloat(document.getElementById('minimumCGPA').value);
    const district = document.getElementById('internshipDistrict').value;
    const stipend = parseFloat(document.getElementById('stipend').value);

    // Parse skills from comma-separated input
    const requiredSkills = requiredSkillsInput.split(',').map(skill => skill.trim()).filter(skill => skill);

    if (!companyName || !roleTitle || requiredSkills.length === 0 || !minimumCGPA || !district || !stipend) {
        showMessage('internshipMessage', 'Please fill all fields correctly', 'error');
        return;
    }

    const internshipData = {
        company_name: companyName,
        role_title: roleTitle,
        required_skills: requiredSkills,
        minimum_cgpa: minimumCGPA,
        district: district,
        stipend: stipend
    };

    // Send POST request to backend
    fetch(`${API_BASE}/add-internship`, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify(internshipData)
    })
    .then(response => {
        if (!response.ok) {
            throw new Error('Failed to add internship');
        }
        return response.json();
    })
    .then(data => {
        showMessage('internshipMessage', `✓ ${data.message}`, 'success');
        document.getElementById('internshipForm').reset();
        loadInternships();
    })
    .catch(error => {
        showMessage('internshipMessage', 'Error adding internship: ' + error.message, 'error');
    });
}

// ========== Dashboard Navigation Handler ==========
function handleDashboardNavigation(e) {
    e.preventDefault();
    const loggedInUser = localStorage.getItem('loggedInUser');
    
    if (!loggedInUser) {
        alert('Please login first');
        return;
    }

    // Redirect to dashboard with logged-in user's email
    window.location.href = `/dashboard?email=${encodeURIComponent(loggedInUser)}`;
}

// ========== Load and Display Internships ==========
function loadInternships() {
    fetch(`${API_BASE}/internships`)
    .then(response => response.json())
    .then(data => {
        const internshipsList = document.getElementById('internshipsList');
        if (!internshipsList) return;

        if (!data.internships || data.internships.length === 0) {
            internshipsList.innerHTML = '<p style="text-align: center; color: #64748b;">No internships posted yet.</p>';
            return;
        }

        internshipsList.innerHTML = data.internships.map(internship => createInternshipCard(internship)).join('');
    })
    .catch(error => console.error('Error loading internships:', error));
}

// ========== Create Internship Card HTML ==========
function createInternshipCard(internship) {
    const stipendFormatted = internship.stipend.toLocaleString('en-IN');
    
    return `
        <div class="internship-card">
            <h4>${internship.role_title}</h4>
            <p class="internship-company">${internship.company_name}</p>
            
            <div class="internship-details">
                <div class="internship-detail">
                    <span class="internship-detail-label">Location</span>
                    <span class="internship-detail-value">${internship.district}</span>
                </div>
                <div class="internship-detail">
                    <span class="internship-detail-label">Min. CGPA</span>
                    <span class="internship-detail-value">${internship.minimum_cgpa.toFixed(2)}</span>
                </div>
                <div class="internship-detail">
                    <span class="internship-detail-label">Stipend</span>
                    <span class="internship-detail-value">₹${stipendFormatted}/mo</span>
                </div>
            </div>
            
            <div style="margin-top: 1rem;">
                <p style="font-weight: 600; margin-bottom: 0.5rem; font-size: 0.9rem; color: #64748b;">Required Skills:</p>
                <div class="skills-list">
                    ${internship.required_skills.map(skill => `<span class="skill-tag">${skill}</span>`).join('')}
                </div>
            </div>
        </div>
    `;
}

// ========== Load Student Matches ==========
function loadMatches(email) {
    fetch(`${API_BASE}/match/${encodeURIComponent(email)}`)
    .then(response => {
        if (!response.ok) {
            throw new Error('Student not found');
        }
        return response.json();
    })
    .then(data => {
        displayStudentProfile(data.student);
        displayMatches(data.matches);
    })
    .catch(error => {
        document.getElementById('matchesContainer').innerHTML = `
            <div style="grid-column: 1/-1; text-align: center; padding: 2rem; color: #ef4444;">
                <p>Error: ${error.message}</p>
                <a href="/" style="color: #6366f1; text-decoration: underline;">← Back to Home</a>
            </div>
        `;
    });
}

// ========== Display Student Profile ==========
function displayStudentProfile(student) {
    const profileContainer = document.getElementById('studentProfile');
    
    const skillsHtml = student.skills
        .map(skill => `<span class="skill-tag">${skill}</span>`)
        .join('');

    profileContainer.innerHTML = `
        <div class="profile-item">
            <label>Full Name</label>
            <div class="value">${student.name}</div>
        </div>
        <div class="profile-item">
            <label>Email</label>
            <div class="value">${student.email}</div>
        </div>
        <div class="profile-item">
            <label>District</label>
            <div class="value">${student.district}</div>
        </div>
        <div class="profile-item">
            <label>CGPA</label>
            <div class="value">${student.cgpa.toFixed(2)}</div>
        </div>
        <div style="grid-column: 1/-1;">
            <label style="font-weight: 600; color: #64748b; display: block; margin-bottom: 0.5rem; font-size: 0.85rem; text-transform: uppercase;">Your Skills</label>
            <div class="skills-list">
                ${skillsHtml}
            </div>
        </div>
    `;
}

// ========== Display Matches ==========
function displayMatches(matches) {
    const matchesContainer = document.getElementById('matchesContainer');
    const noMatchesMessage = document.getElementById('noMatchesMessage');

    if (!matches || matches.length === 0) {
        matchesContainer.innerHTML = '';
        noMatchesMessage.style.display = 'block';
        return;
    }

    noMatchesMessage.style.display = 'none';
    matchesContainer.innerHTML = matches
        .filter(match => match.match_score > 0)
        .map(match => createMatchCard(match))
        .join('');

    // Animate progress bars after rendering
    setTimeout(animateProgressBars, 100);
}

// ========== Create Match Card HTML ==========
function createMatchCard(match) {
    const score = match.match_score;
    const scoreClass = score >= 80 ? 'high' : score >= 50 ? 'medium' : 'low';
    const scoreColor = score >= 80 ? '#10b981' : score >= 50 ? '#f59e0b' : '#ef4444';
    
    const internship = match.internship;
    const stipendFormatted = internship.stipend.toLocaleString('en-IN');

    return `
        <div class="match-card">
            <h3>${internship.role_title}</h3>
            <p class="company-name">🏢 ${internship.company_name}</p>

            <div class="match-score-container">
                <div class="match-score-label">
                    <span>Match Score</span>
                    <span class="match-percentage ${scoreClass}">${score.toFixed(1)}%</span>
                </div>
                <div class="progress-bar">
                    <div class="progress-fill" style="width: 0%; background: linear-gradient(90deg, ${scoreColor} 0%, ${scoreColor}88 100%);" data-width="${score}%"></div>
                </div>
            </div>

            <div class="match-details">
                <div class="detail-row">
                    <span class="detail-label">📍 Location</span>
                    <span class="detail-value">${internship.district}</span>
                </div>
                <div class="detail-row">
                    <span class="detail-label">💼 Minimum CGPA</span>
                    <span class="detail-value">${internship.minimum_cgpa.toFixed(2)}</span>
                </div>
                <div class="detail-row">
                    <span class="detail-label">💰 Stipend</span>
                    <span class="detail-value">₹${stipendFormatted}/month</span>
                </div>
            </div>

            <div style="margin-top: 1.5rem;">
                <p style="font-weight: 600; margin-bottom: 0.8rem; font-size: 0.9rem; color: #64748b;">Required Skills</p>
                <div class="skills-list">
                    ${internship.required_skills.map(skill => `<span class="skill-tag">${skill}</span>`).join('')}
                </div>
            </div>
        </div>
    `;
}

// ========== Animate Progress Bars ==========
function animateProgressBars() {
    const progressFills = document.querySelectorAll('.progress-fill');
    progressFills.forEach(fill => {
        const width = fill.getAttribute('data-width');
        fill.style.width = width;
    });
}

// ========== Show Message Helper ==========
function showMessage(elementId, message, type) {
    const messageEl = document.getElementById(elementId);
    if (!messageEl) return;

    messageEl.textContent = message;
    messageEl.className = `message ${type}`;
    
    // Auto-hide message after 5 seconds
    setTimeout(() => {
        messageEl.className = 'message';
    }, 5000);
}
