import { useState, useEffect, useRef } from 'react';
import './App.css';

// Public API for polling (Credit: https://github.com/JeremyTsaii/leetcode-stats-api or others)
// Using a reliable public proxy to check stats without hitting CORS or requiring auth on our end.
// Backup: 'https://leetcode-stats-api.herokuapp.com/'
const API_BASE = "https://leetcode-stats-api.herokuapp.com";

function App() {
    const [username, setUsername] = useState(localStorage.getItem('lc_username') || '');
    const [status, setStatus] = useState('idle'); // idle, locked, unlocked
    const [stats, setStats] = useState(null);
    const [baseline, setBaseline] = useState(0);

    const intervalRef = useRef(null);
    const isLocking = useRef(false);
    const isUnlocking = useRef(false);

    // Initial load
    useEffect(() => {
        if (username) {
            checkStats();
            startPolling();
        }
    }, []);

    // Periodic Enforcement
    useEffect(() => {
        let enforceTimer = null;
        if (status === 'locked') {
            enforceTimer = setInterval(() => {
                if (window.go?.main?.App?.MinimizeOthers) {
                    window.go.main.App.MinimizeOthers();
                }
            }, 3000); // Check every 8s
        }
        return () => {
            if (enforceTimer) clearInterval(enforceTimer);
        };
    }, [status]);

    const startPolling = () => {
        if (intervalRef.current) clearInterval(intervalRef.current);
        intervalRef.current = setInterval(checkStats, 3000); // Check every 3s
    };

    const checkStats = async () => {
        if (!username) return;

        try {
            // Fetch Public Stats
            // This API returns JSON with 'totalSolved', 'totalQuestions', etc.
            const res = await fetch(`${API_BASE}/${username}`);
            const data = await res.json();

            if (data.status === "error") {
                console.error("User likely not found");
                return;
            }

            const currentSolved = data.totalSolved;
            setStats(data);

            // Check baseline logic
            const today = new Date().toDateString();
            const storedDate = localStorage.getItem('lc_last_date');

            // If new day, reset baseline logic
            if (storedDate !== today) {
                // New day!
                // We haven't recorded a completion today yet.
                // We set baseline to currentSolved IF we haven't set it for today yet.
                const baselineSetKey = `lc_baseline_set_${today}`;
                if (!localStorage.getItem(baselineSetKey)) {
                    localStorage.setItem('lc_baseline', currentSolved);
                    localStorage.setItem(baselineSetKey, 'true');
                    setBaseline(currentSolved);

                    // Force Lock!
                    lock();
                } else {
                    setBaseline(parseInt(localStorage.getItem('lc_baseline')));
                }
                localStorage.setItem('lc_last_date', today);
            } else {
                setBaseline(parseInt(localStorage.getItem('lc_baseline') || '0'));
            }

            // Verify
            const storedBaseline = parseInt(localStorage.getItem('lc_baseline') || '0');

            if (currentSolved > storedBaseline) {
                unlock();
            } else if (status !== 'unlocked' && !isLocking.current) {
                lock();
            }

        } catch (e) {
            console.error("Polling error", e);
        }
    };

    const lock = async () => {
        if (isLocking.current) return;
        isLocking.current = true;
        isUnlocking.current = false;
        setStatus('locked');

        if (window.go?.main?.App?.LockSystem) {
            await window.go.main.App.LockSystem();
        }

        if (window.go?.main?.App?.MinimizeOthers) {
            await window.go.main.App.MinimizeOthers();
        }
    };

    const unlock = async () => {
        if (isUnlocking.current) return;
        isUnlocking.current = true;
        isLocking.current = false;
        setStatus('unlocked');

        if (window.go?.main?.App?.UnlockSystem) {
            await window.go.main.App.UnlockSystem();
        }
    };

    const handleStart = () => {
        if (username) {
            localStorage.setItem('lc_username', username);
            checkStats();
            startPolling();
        }
    };

    const launchLeetCode = async () => {
        if (window.go?.main?.App?.GoToBackground) {
            await window.go.main.App.GoToBackground();
        }
        if (window.go?.main?.App?.LaunchKiosk) {
            await window.go.main.App.LaunchKiosk("https://leetcode.com");
        }
    };

    return (
        <div className={`container ${status}`}>
            <header>
                <div className="logo">LeetCode Forcer</div>
            </header>

            <main>
                {status === 'idle' && (
                    <div className="card">
                        <h2>Setup</h2>
                        <p>Enter your LeetCode username (must be public).</p>
                        <input
                            value={username}
                            onChange={e => setUsername(e.target.value)}
                            placeholder="username"
                        />
                        <button className="primary-btn" onClick={handleStart}>Start Tracking</button>
                    </div>
                )}

                {status === 'locked' && (
                    <div className="card locked">
                        <h2>🔒 MODE ACTIVE</h2>
                        <p>You must solve a problem today.</p>

                        <div className="stats-display">
                            <div className="stat-row">
                                <span>Solved Total:</span>
                                <strong>{stats?.totalSolved || '...'}</strong>
                            </div>
                            <div className="stat-row">
                                <span>Target:</span>
                                <strong>{baseline + 1}</strong>
                            </div>
                        </div>

                        <div className="action-area">
                            <p>Click below to open LeetCode. This app will hide so you can focus.</p>
                            <button className="primary-btn pulse-btn" onClick={launchLeetCode}>
                                LAUNCH LEETCODE
                            </button>
                            <p className="hint">
                                Once you solve it, the app will automatically unlock.
                            </p>
                        </div>
                    </div>
                )}

                {status === 'unlocked' && (
                    <div className="card unlocked">
                        <h2>🎉 FREEDOM</h2>
                        <p>Goal reached!</p>
                        <p>Total Solved: {stats?.totalSolved}</p>
                        <button className="secondary-btn" onClick={() => {
                            if (window.go?.main?.App?.BringToFront) {
                                window.go.main.App.BringToFront().then(() => window.runtime.Quit());
                            } else {
                                window.runtime.Quit();
                            }
                        }}>
                            Exit App
                        </button>
                    </div>
                )}
            </main>
        </div>
    );
}

export default App;
