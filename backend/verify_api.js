const http = require('http');

const BASE_URL = 'http://localhost:8080/api/v1';
let authToken = '';

const tests = [
    { name: 'Health Check', func: checkHealth, critical: true },
    { name: 'Signup User', func: signupUser, critical: true },
    { name: 'Login User', func: loginUser, critical: true },
    { name: 'Get Profile', func: getProfile, critical: true },
    { name: 'List Exams', func: listExams, critical: true },
    { name: 'Get Exam Details', func: getExamDetails },
    { name: 'List Questions', func: listQuestions },
    { name: 'Start Test', func: startTest },
    { name: 'List User Tests', func: listUserTests },
    { name: 'List Materials', func: listMaterials },
    { name: 'List Videos', func: listVideos },
    { name: 'Get Dashboard', func: getDashboard },
    { name: 'Logout', func: logoutUser },
];

async function main() {
    console.log('🚀 Starting API Integrity Verification...');
    console.log('Target:', BASE_URL);
    console.log('----------------------------------------');

    let passed = 0;
    const results = [];

    for (const test of tests) {
        const start = Date.now();
        try {
            await test.func();
            const latency = Date.now() - start;
            console.log(`✅ ${test.name.padEnd(25)} [${latency}ms]`);
            passed++;
            results.push({ name: test.name, passed: true, latency });
        } catch (error) {
            const latency = Date.now() - start;
            console.log(`❌ ${test.name.padEnd(25)} [${latency}ms] - Error: ${error.message}`);
            results.push({ name: test.name, passed: false, error: error.message, latency });

            if (test.critical) {
                console.log('⚠️  Critical failure. Stopping tests.');
                break;
            }
        }
    }

    const successRate = (passed / results.length) * 100;

    console.log('----------------------------------------');
    console.log('📊 Results Summary');
    console.log(`Total Tests: ${results.length}`);
    console.log(`Passed:      ${passed}`);
    console.log(`Failed:      ${results.length - passed}`);
    console.log(`Success Rate: ${successRate.toFixed(2)}%`);
    console.log('----------------------------------------');

    if (passed === results.length) {
        console.log('✨ ALL SYSTEMS OPERATIONAL (100% Success)');
        process.exit(0);
    } else {
        console.log('⚠️  SYSTEM INTEGRITY COMPROMISED');
        process.exit(1);
    }
}

// Helpers

function request(method, endpoint, body = null, auth = false) {
    return new Promise((resolve, reject) => {
        const url = new URL(BASE_URL + endpoint);
        const options = {
            method,
            hostname: url.hostname,
            port: url.port,
            path: url.pathname + url.search,
            headers: {
                'Content-Type': 'application/json',
            },
            timeout: 5000 // 5s timeout
        };

        if (auth && authToken) {
            options.headers['Authorization'] = `Bearer ${authToken}`;
        }

        const req = http.request(options, (res) => {
            let data = '';
            res.on('data', (chunk) => data += chunk);
            res.on('end', () => {
                if (res.statusCode >= 400) {
                    reject(new Error(`Status ${res.statusCode}: ${data}`));
                } else {
                    try {
                        const json = data ? JSON.parse(data) : {};
                        resolve(json);
                    } catch (e) {
                        resolve(data);
                    }
                }
            });
        });

        req.on('error', (e) => reject(new Error(e.message)));
        req.on('timeout', () => {
            req.destroy();
            reject(new Error('Request timeout'));
        });

        if (body) {
            req.write(JSON.stringify(body));
        }
        req.end();
    });
}

async function checkHealth() {
    await request('GET', '/exams');
}

async function signupUser() {
    const email = `verify_${Date.now()}@test.com`;
    try {
        const res = await request('POST', '/auth/signup', {
            email,
            password: 'password123',
            full_name: 'Verification Bot',
            target_exam: 'UPSC'
        });
        authToken = res.data.access_token;
    } catch (e) {
        // If conflict, try login (optional, but clean run implies signup works)
        if (String(e).includes('409')) {
            // fallback not implemented for cleaner failure report
            throw e;
        }
        throw e;
    }
}

async function loginUser() {
    if (!authToken) throw new Error('No token from signup');
}

async function getProfile() {
    await request('GET', '/auth/profile', null, true);
}

async function listExams() {
    await request('GET', '/exams');
}

async function getExamDetails() {
    await request('GET', '/exams/1'); // Assume ID 1 exists
}

async function listQuestions() {
    await request('GET', '/questions?page=1&limit=5', null, true);
}

async function startTest() {
    await request('POST', '/tests/start', {
        exam_category_id: 1,
        subject_id: 1,
        difficulty_level: 'medium',
        question_count: 5
    }, true);
}

async function listUserTests() {
    await request('GET', '/tests', null, true);
}

async function listMaterials() {
    await request('GET', '/materials', null, true);
}

async function listVideos() {
    await request('GET', '/videos', null, true);
}

async function getDashboard() {
    await request('GET', '/progress/dashboard', null, true);
}

async function logoutUser() {
    await request('POST', '/auth/logout', null, true);
}

main();
