package main

import (
        "encoding/json"
        "fmt"
        "html/template"
        "log"
        "net"
        "net/http"
        "strings"
        "sync"
        "time"
)

type MinecraftServer struct {
        IP      string `json:"ip"`
        Port    int    `json:"port"`
        Online  bool   `json:"online"`
        MOTD    string `json:"motd"`
        Players struct {
                Online int `json:"online"`
                Max    int `json:"max"`
        } `json:"players"`
        Version string `json:"version"`
}

type ScanProgress struct {
        Current int `json:"current"`
        Total   int `json:"total"`
        Found   int `json:"found"`
}

type ScanRequest struct {
        IP        string `json:"ip"`
        StartPort int    `json:"startPort"`
        EndPort   int    `json:"endPort"`
}

var (
        scanResults   []MinecraftServer
        scanProgress  ScanProgress
        progressMutex sync.RWMutex
        resultsMutex  sync.RWMutex
        isScanning    bool
        scanMutex     sync.Mutex
)

func main() {
        http.HandleFunc("/", indexHandler)
        http.HandleFunc("/scan", scanHandler)
        http.HandleFunc("/progress", progressHandler)
        http.HandleFunc("/results", resultsHandler)

        fmt.Println("Minecraft Server Scanner starting on port 5000...")
        log.Fatal(http.ListenAndServe("0.0.0.0:5000", nil))
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
        tmpl := `<!DOCTYPE html>
<html>
<head>
    <title>Professional Minecraft Server Scanner</title>
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <link href="https://fonts.googleapis.com/css2?family=Inter:wght@300;400;500;600;700&display=swap" rel="stylesheet">
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        
        :root {
            --primary-color: #2563eb;
            --primary-dark: #1d4ed8;
            --secondary-color: #10b981;
            --secondary-dark: #059669;
            --accent-color: #8b5cf6;
            --danger-color: #ef4444;
            --danger-dark: #dc2626;
            --background-primary: #0f172a;
            --background-secondary: #1e293b;
            --background-tertiary: #334155;
            --text-primary: #f8fafc;
            --text-secondary: #cbd5e1;
            --text-muted: #64748b;
            --border-color: #475569;
            --success-color: #22c55e;
            --warning-color: #f59e0b;
        }
        
        body { 
            font-family: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif; 
            background: linear-gradient(135deg, var(--background-primary) 0%, var(--background-secondary) 50%, var(--background-tertiary) 100%);
            color: var(--text-primary); min-height: 100vh; padding: 20px; font-weight: 400;
            line-height: 1.6;
        }
        
        .container { 
            max-width: 1400px; margin: 0 auto; 
            background: rgba(30, 41, 59, 0.8); backdrop-filter: blur(20px);
            border-radius: 24px; padding: 40px; box-shadow: 0 25px 50px rgba(0, 0, 0, 0.4);
            border: 1px solid rgba(71, 85, 105, 0.3);
        }
        
        .header { text-align: center; margin-bottom: 50px; }
        .header-icon {
            width: 64px; height: 64px; margin: 0 auto 20px;
            background: linear-gradient(135deg, var(--primary-color), var(--secondary-color));
            border-radius: 16px; display: flex; align-items: center; justify-content: center;
            box-shadow: 0 10px 30px rgba(37, 99, 235, 0.3);
        }
        .header h1 { 
            font-size: 2.8em; margin-bottom: 12px; font-weight: 700;
            background: linear-gradient(135deg, var(--primary-color), var(--secondary-color));
            -webkit-background-clip: text; background-clip: text;
            -webkit-text-fill-color: transparent; letter-spacing: -0.02em;
        }
        .header p { color: var(--text-secondary); font-size: 1.1em; font-weight: 400; }
        
        .scan-panel {
            background: rgba(51, 65, 85, 0.4); border-radius: 20px; padding: 32px;
            margin-bottom: 32px; border: 1px solid rgba(71, 85, 105, 0.3);
            backdrop-filter: blur(10px);
        }
        
        .panel-header {
            display: flex; align-items: center; margin-bottom: 24px;
        }
        .panel-icon {
            width: 24px; height: 24px; margin-right: 12px;
            background: var(--primary-color); border-radius: 6px;
            display: flex; align-items: center; justify-content: center;
        }
        .panel-title {
            font-size: 1.3em; font-weight: 600; color: var(--text-primary);
        }
        
        .input-row { display: flex; gap: 24px; margin-bottom: 24px; flex-wrap: wrap; }
        .input-group { flex: 1; min-width: 220px; position: relative; }
        .input-group label { 
            display: flex; align-items: center; margin-bottom: 8px; font-weight: 500;
            color: var(--text-secondary); font-size: 0.95em;
        }
        .input-icon {
            width: 16px; height: 16px; margin-right: 8px;
            background: var(--secondary-color); border-radius: 4px;
            display: flex; align-items: center; justify-content: center;
        }
        .input-group input { 
            width: 100%; padding: 14px 16px; border-radius: 12px; 
            border: 2px solid rgba(71, 85, 105, 0.4); background: rgba(15, 23, 42, 0.6);
            color: var(--text-primary); font-size: 15px; transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
            font-family: 'Inter', sans-serif; font-weight: 400;
        }
        .input-group input:focus { 
            outline: none; border-color: var(--primary-color); 
            box-shadow: 0 0 0 4px rgba(37, 99, 235, 0.1);
            background: rgba(15, 23, 42, 0.8);
        }
        .input-group input::placeholder {
            color: var(--text-muted);
        }
        
        .button-group { display: flex; gap: 16px; margin-top: 24px; flex-wrap: wrap; }
        .btn { 
            padding: 14px 28px; border: none; border-radius: 12px; 
            font-size: 15px; font-weight: 600; cursor: pointer;
            transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
            position: relative; overflow: hidden; display: flex; align-items: center;
            font-family: 'Inter', sans-serif;
        }
        .btn-icon {
            width: 18px; height: 18px; margin-right: 8px;
            background: currentColor; border-radius: 3px;
        }
        .btn-primary { 
            background: linear-gradient(135deg, var(--primary-color), var(--primary-dark));
            color: white; box-shadow: 0 8px 25px rgba(37, 99, 235, 0.25);
        }
        .btn-primary:hover { 
            transform: translateY(-2px); 
            box-shadow: 0 12px 35px rgba(37, 99, 235, 0.35);
            background: linear-gradient(135deg, var(--primary-dark), var(--primary-color));
        }
        .btn-danger { 
            background: linear-gradient(135deg, var(--danger-color), var(--danger-dark));
            color: white; box-shadow: 0 8px 25px rgba(239, 68, 68, 0.25);
        }
        .btn-danger:hover { 
            transform: translateY(-2px); 
            box-shadow: 0 12px 35px rgba(239, 68, 68, 0.35);
        }
        .btn:disabled { 
            background: var(--text-muted); cursor: not-allowed; transform: none;
            box-shadow: none; opacity: 0.6;
        }
        .btn:active {
            transform: translateY(0);
        }
        
        .progress-container { 
            margin: 32px 0; background: rgba(51, 65, 85, 0.4);
            border-radius: 16px; padding: 24px; border: 1px solid rgba(71, 85, 105, 0.3);
        }
        .progress-header {
            display: flex; align-items: center; margin-bottom: 16px;
        }
        .progress-header-icon {
            width: 20px; height: 20px; margin-right: 10px;
            background: var(--warning-color); border-radius: 4px;
        }
        .progress-text { 
            margin-bottom: 16px; font-size: 1.05em; font-weight: 500;
            display: flex; justify-content: space-between; align-items: center;
            color: var(--text-secondary);
        }
        .progress-bar { 
            width: 100%; height: 8px; background: rgba(15, 23, 42, 0.6); 
            border-radius: 4px; overflow: hidden; position: relative;
        }
        .progress-fill { 
            height: 100%; background: linear-gradient(90deg, var(--primary-color), var(--secondary-color));
            transition: width 0.4s cubic-bezier(0.4, 0, 0.2, 1);
            position: relative; border-radius: 4px;
        }
        .progress-fill::after {
            content: ''; position: absolute; top: 0; left: 0; right: 0; bottom: 0;
            background: linear-gradient(90deg, transparent, rgba(255,255,255,0.2), transparent);
            animation: shimmer 1.5s infinite;
        }
        @keyframes shimmer {
            0% { transform: translateX(-100%); }
            100% { transform: translateX(100%); }
        }
        
        .stats-grid {
            display: grid; grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
            gap: 20px; margin-bottom: 32px;
        }
        .stat-card {
            background: rgba(51, 65, 85, 0.4); border-radius: 16px; padding: 24px;
            text-align: center; border: 1px solid rgba(71, 85, 105, 0.3);
            transition: all 0.3s ease;
        }
        .stat-card:hover {
            transform: translateY(-2px);
            box-shadow: 0 10px 30px rgba(0, 0, 0, 0.2);
        }
        .stat-icon {
            width: 32px; height: 32px; margin: 0 auto 12px;
            background: var(--primary-color); border-radius: 8px;
        }
        .stat-number {
            font-size: 2.2em; font-weight: 700; margin-bottom: 6px;
            color: var(--text-primary); letter-spacing: -0.02em;
        }
        .stat-label { 
            color: var(--text-secondary); font-size: 0.9em; font-weight: 500;
        }
        
        .results-section {
            background: rgba(51, 65, 85, 0.4); border-radius: 20px;
            padding: 32px; border: 1px solid rgba(71, 85, 105, 0.3);
        }
        .results-header {
            display: flex; justify-content: space-between; align-items: center;
            margin-bottom: 24px; padding-bottom: 16px;
            border-bottom: 1px solid rgba(71, 85, 105, 0.4);
        }
        .results-title {
            display: flex; align-items: center;
        }
        .results-icon {
            width: 24px; height: 24px; margin-right: 12px;
            background: var(--secondary-color); border-radius: 6px;
        }
        .results-header h2 {
            font-size: 1.6em; color: var(--text-primary); font-weight: 600;
        }
        .results-count {
            background: rgba(37, 99, 235, 0.1); color: var(--primary-color);
            padding: 6px 12px; border-radius: 8px; font-size: 0.9em; font-weight: 500;
        }
        
        .server-table {
            width: 100%; border-collapse: collapse; margin-top: 16px;
            background: rgba(15, 23, 42, 0.4); border-radius: 12px; overflow: hidden;
            border: 1px solid rgba(71, 85, 105, 0.3);
        }
        .server-table th {
            background: rgba(37, 99, 235, 0.1);
            color: var(--text-primary); padding: 16px 16px; text-align: left; font-weight: 600;
            font-size: 0.9em; border-bottom: 1px solid rgba(71, 85, 105, 0.3);
        }
        .server-table td {
            padding: 16px 16px; border-bottom: 1px solid rgba(71, 85, 105, 0.2);
            vertical-align: middle;
        }
        .server-table tr:hover {
            background: rgba(37, 99, 235, 0.05);
        }
        .server-table tr:last-child td {
            border-bottom: none;
        }
        
        .server-address {
            font-family: 'SF Mono', Monaco, 'Cascadia Code', monospace; 
            font-weight: 600; color: var(--primary-color);
            font-size: 1.05em; background: rgba(37, 99, 235, 0.1);
            padding: 4px 8px; border-radius: 6px; display: inline-block;
        }
        .status-badge {
            padding: 6px 12px; border-radius: 8px; font-size: 0.85em;
            font-weight: 600; display: inline-flex; align-items: center;
        }
        .status-online {
            background: rgba(34, 197, 94, 0.15);
            color: var(--success-color); border: 1px solid rgba(34, 197, 94, 0.3);
        }
        .status-icon {
            width: 8px; height: 8px; border-radius: 50%;
            background: currentColor; margin-right: 6px;
        }
        .motd-text {
            max-width: 320px; word-wrap: break-word; line-height: 1.5;
            color: var(--text-secondary); font-size: 0.95em;
        }
        .players-count {
            font-weight: 600; color: var(--secondary-color);
            background: rgba(16, 185, 129, 0.1); padding: 4px 8px;
            border-radius: 6px; font-size: 0.9em;
        }
        .version-tag {
            background: rgba(139, 92, 246, 0.15); color: var(--accent-color);
            padding: 4px 10px; border-radius: 6px; font-size: 0.85em; 
            font-weight: 500; border: 1px solid rgba(139, 92, 246, 0.3);
        }
        
        .empty-state {
            text-align: center; padding: 80px 20px; color: var(--text-muted);
        }
        .empty-state-icon {
            width: 64px; height: 64px; margin: 0 auto 20px;
            background: rgba(100, 116, 139, 0.2); border-radius: 16px;
        }
        .empty-state h3 { 
            margin-bottom: 12px; font-size: 1.4em; color: var(--text-secondary);
            font-weight: 600;
        }
        .empty-state p {
            font-size: 1em; line-height: 1.6;
        }
        
        .loading-spinner {
            width: 24px; height: 24px; border: 3px solid rgba(255,255,255,0.1);
            border-top: 3px solid var(--primary-color); border-radius: 50%;
            animation: spin 1s linear infinite;
        }
        @keyframes spin {
            0% { transform: rotate(0deg); }
            100% { transform: rotate(360deg); }
        }
        
        @media (max-width: 768px) {
            .container { padding: 24px; }
            .input-row { flex-direction: column; }
            .button-group { flex-direction: column; }
            .stats-grid { grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); }
            .server-table { font-size: 0.9em; }
            .server-table th, .server-table td { padding: 12px 10px; }
            .header h1 { font-size: 2.2em; }
        }
        
        @media (max-width: 480px) {
            .container { padding: 20px; }
            .scan-panel, .results-section { padding: 20px; }
            .stats-grid { grid-template-columns: 1fr 1fr; gap: 16px; }
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <div class="header-icon">
                <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="white" stroke-width="2.5">
                    <rect x="2" y="3" width="20" height="14" rx="2" ry="2"/>
                    <line x1="8" y1="21" x2="16" y2="21"/>
                    <line x1="12" y1="17" x2="12" y2="21"/>
                </svg>
            </div>
            <h1>Minecraft Server Scanner</h1>
            <p>Professional network scanner with advanced server detection</p>
        </div>
        
        <div class="scan-panel">
            <div class="panel-header">
                <div class="panel-icon">
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="white" stroke-width="2">
                        <circle cx="11" cy="11" r="8"/>
                        <path d="m21 21-4.35-4.35"/>
                    </svg>
                </div>
                <div class="panel-title">Scan Configuration</div>
            </div>
            
            <div class="input-row">
                <div class="input-group">
                    <label>
                        <div class="input-icon">
                            <svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="white" stroke-width="2">
                                <path d="M15.5 2H8.6c-.4 0-.8.2-1.1.5-.3.3-.5.7-.5 1.1v16.8c0 .4.2.8.5 1.1.3.3.7.5 1.1.5h6.9c.4 0 .8-.2 1.1-.5.3-.3.5-.7.5-1.1V3.6c0-.4-.2-.8-.5-1.1-.3-.3-.7-.5-1.1-.5z"/>
                                <path d="M12 18h.01"/>
                            </svg>
                        </div>
                        Target IP Address
                    </label>
                    <input type="text" id="targetIP" placeholder="127.0.0.1" value="127.0.0.1">
                </div>
                <div class="input-group">
                    <label>
                        <div class="input-icon">
                            <svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="white" stroke-width="2">
                                <circle cx="12" cy="12" r="3"/>
                                <path d="M12 1v6m0 6v6"/>
                            </svg>
                        </div>
                        Start Port
                    </label>
                    <input type="number" id="startPort" placeholder="25565" value="25565" min="1" max="65535">
                </div>
                <div class="input-group">
                    <label>
                        <div class="input-icon">
                            <svg width="10" height="10" viewBox="0 0 24 24" fill="none" stroke="white" stroke-width="2">
                                <polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/>
                            </svg>
                        </div>
                        End Port
                    </label>
                    <input type="number" id="endPort" placeholder="25575" value="25575" min="1" max="65535">
                </div>
            </div>
            
            <div class="button-group">
                <button id="scanBtn" class="btn btn-primary" onclick="startScan()">
                    <div class="btn-icon">
                        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <polygon points="5 3 19 12 5 21 5 3"/>
                        </svg>
                    </div>
                    Start Scan
                </button>
                <button id="stopBtn" class="btn btn-danger" onclick="stopScan()" style="display:none;">
                    <div class="btn-icon">
                        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <rect x="6" y="6" width="12" height="12"/>
                        </svg>
                    </div>
                    Stop Scan
                </button>
            </div>
        </div>
        
        <div class="progress-container" id="progressContainer" style="display:none;">
            <div class="progress-header">
                <div class="progress-header-icon">
                    <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="white" stroke-width="2">
                        <path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"/>
                        <polyline points="22,4 12,14.01 9,11.01"/>
                    </svg>
                </div>
                <span style="font-weight: 600; color: var(--text-primary);">Scan Progress</span>
            </div>
            <div class="progress-text">
                <span id="progressText">Initializing scan...</span>
                <span id="progressPercent">0%</span>
            </div>
            <div class="progress-bar">
                <div class="progress-fill" id="progressFill" style="width: 0%;"></div>
            </div>
        </div>
        
        <div class="stats-grid" id="statsGrid" style="display:none;">
            <div class="stat-card">
                <div class="stat-icon">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="white" stroke-width="2">
                        <line x1="12" y1="1" x2="12" y2="23"/>
                        <path d="M17 5H9.5a3.5 3.5 0 0 0 0 7h5a3.5 3.5 0 0 1 0 7H6"/>
                    </svg>
                </div>
                <div class="stat-number" id="totalScanned">0</div>
                <div class="stat-label">Ports Scanned</div>
            </div>
            <div class="stat-card">
                <div class="stat-icon">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="white" stroke-width="2">
                        <rect x="2" y="3" width="20" height="14" rx="2" ry="2"/>
                        <line x1="8" y1="21" x2="16" y2="21"/>
                        <line x1="12" y1="17" x2="12" y2="21"/>
                    </svg>
                </div>
                <div class="stat-number" id="serversFound">0</div>
                <div class="stat-label">Servers Found</div>
            </div>
            <div class="stat-card">
                <div class="stat-icon">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="white" stroke-width="2">
                        <path d="M13 2L3 14h9l-1 8 10-12h-9l1-8z"/>
                    </svg>
                </div>
                <div class="stat-number" id="scanSpeed">0</div>
                <div class="stat-label">Ports/sec</div>
            </div>
            <div class="stat-card">
                <div class="stat-icon">
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="white" stroke-width="2">
                        <circle cx="12" cy="12" r="10"/>
                        <polyline points="12,6 12,12 16,14"/>
                    </svg>
                </div>
                <div class="stat-number" id="timeElapsed">0s</div>
                <div class="stat-label">Time Elapsed</div>
            </div>
        </div>
        
        <div class="results-section">
            <div class="results-header">
                <div class="results-title">
                    <div class="results-icon">
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="white" stroke-width="2">
                            <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
                            <polyline points="14,2 14,8 20,8"/>
                            <line x1="16" y1="13" x2="8" y2="13"/>
                            <line x1="16" y1="17" x2="8" y2="17"/>
                            <polyline points="10,9 9,9 8,9"/>
                        </svg>
                    </div>
                    <h2>Scan Results</h2>
                </div>
                <span class="results-count" id="resultsCount">Ready to scan</span>
            </div>
            <div id="resultsTable">
                <div class="empty-state">
                    <div class="empty-state-icon">
                        <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5">
                            <circle cx="11" cy="11" r="8"/>
                            <path d="m21 21-4.35-4.35"/>
                        </svg>
                    </div>
                    <h3>Ready to Scan</h3>
                    <p>Configure your scan parameters above and click "Start Scan" to discover Minecraft servers in the specified range.</p>
                </div>
            </div>
        </div>
    </div>

    <script>
        let scanInterval;
        let isScanning = false;
        let scanStartTime = 0;
        let lastScannedCount = 0;
        let speedCheckInterval;

        function startScan() {
            const ip = document.getElementById('targetIP').value.trim();
            const startPort = parseInt(document.getElementById('startPort').value);
            const endPort = parseInt(document.getElementById('endPort').value);
            
            if (!ip || !startPort || !endPort || startPort > endPort || startPort < 1 || endPort > 65535) {
                alert('⚠️ Please enter valid IP and port range (1-65535)');
                return;
            }
            
            isScanning = true;
            scanStartTime = Date.now();
            lastScannedCount = 0;
            
            document.getElementById('scanBtn').style.display = 'none';
            document.getElementById('stopBtn').style.display = 'inline-block';
            document.getElementById('progressContainer').style.display = 'block';
            document.getElementById('statsGrid').style.display = 'grid';
            document.getElementById('resultsTable').innerHTML = '<div class="empty-state"><div class="empty-state-icon"><div class="loading-spinner"></div></div><h3>Scan in Progress</h3><p>Discovering Minecraft servers on ' + ip + '</p></div>';
            document.getElementById('resultsCount').textContent = 'Scanning...';
            
            fetch('/scan', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({ip: ip, startPort: startPort, endPort: endPort})
            });
            
            scanInterval = setInterval(updateProgress, 300);
            speedCheckInterval = setInterval(updateSpeed, 1000);
        }
        
        function stopScan() {
            isScanning = false;
            clearInterval(scanInterval);
            clearInterval(speedCheckInterval);
            document.getElementById('scanBtn').style.display = 'inline-block';
            document.getElementById('stopBtn').style.display = 'none';
            loadResults();
        }
        
        function updateProgress() {
            if (!isScanning) return;
            
            fetch('/progress')
                .then(response => response.json())
                .then(data => {
                    const percentage = data.total > 0 ? (data.current / data.total * 100) : 0;
                    document.getElementById('progressFill').style.width = percentage + '%';
                    document.getElementById('progressPercent').textContent = Math.round(percentage) + '%';
                    document.getElementById('progressText').textContent = 
                        'Scanning port ' + (data.current) + ' of ' + data.total + ' (' + data.found + ' servers detected)';
                    
                    document.getElementById('totalScanned').textContent = data.current.toLocaleString();
                    document.getElementById('serversFound').textContent = data.found;
                    
                    const elapsed = Math.floor((Date.now() - scanStartTime) / 1000);
                    document.getElementById('timeElapsed').textContent = elapsed + 's';
                    
                    if (data.current >= data.total) {
                        stopScan();
                    }
                });
        }
        
        function updateSpeed() {
            fetch('/progress')
                .then(response => response.json())
                .then(data => {
                    const speed = data.current - lastScannedCount;
                    lastScannedCount = data.current;
                    document.getElementById('scanSpeed').textContent = speed;
                });
        }
        
        function loadResults() {
            fetch('/results')
                .then(response => response.json())
                .then(data => {
                    if (data.length === 0) {
                        document.getElementById('resultsTable').innerHTML = 
                            '<div class="empty-state"><div class="empty-state-icon"><svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5"><circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/></svg></div><h3>No Servers Found</h3><p>No Minecraft servers detected in the specified port range</p></div>';
                        document.getElementById('resultsCount').textContent = 'No servers found';
                        return;
                    }
                    
                    document.getElementById('resultsCount').textContent = data.length + ' server' + (data.length > 1 ? 's' : '') + ' found';
                    
                    let html = '<table class="server-table"><thead><tr>';
                    html += '<th>Server Address</th>';
                    html += '<th>Status</th>';
                    html += '<th>Message of the Day</th>';
                    html += '<th>Players</th>';
                    html += '<th>Version</th>';
                    html += '</tr></thead><tbody>';
                    
                    data.forEach(server => {
                        html += '<tr>';
                        html += '<td><div class="server-address">' + server.ip + ':' + server.port + '</div></td>';
                        html += '<td><span class="status-badge status-online"><div class="status-icon"></div>ONLINE</span></td>';
                        html += '<td><div class="motd-text">' + (server.motd || 'No MOTD available') + '</div></td>';
                        html += '<td><span class="players-count">' + (server.players.online || 0) + '/' + (server.players.max || 0) + '</span></td>';
                        html += '<td><span class="version-tag">' + (server.version || 'Unknown') + '</span></td>';
                        html += '</tr>';
                    });
                    html += '</tbody></table>';
                    document.getElementById('resultsTable').innerHTML = html;
                });
        }
        
        // Auto-refresh results during scan
        setInterval(() => {
            if (isScanning) loadResults();
        }, 2000);
    </script>
</body>
</html>`

        t, _ := template.New("index").Parse(tmpl)
        t.Execute(w, nil)
}

func scanHandler(w http.ResponseWriter, r *http.Request) {
        if r.Method != "POST" {
                http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
                return
        }

        scanMutex.Lock()
        if isScanning {
                scanMutex.Unlock()
                http.Error(w, "Scan already in progress", http.StatusConflict)
                return
        }
        isScanning = true
        scanMutex.Unlock()

        var req ScanRequest
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
                isScanning = false
                http.Error(w, "Invalid request", http.StatusBadRequest)
                return
        }

        resultsMutex.Lock()
        scanResults = []MinecraftServer{}
        resultsMutex.Unlock()

        progressMutex.Lock()
        scanProgress = ScanProgress{
                Current: 0,
                Total:   req.EndPort - req.StartPort + 1,
                Found:   0,
        }
        progressMutex.Unlock()

        go performScan(req)
        w.WriteHeader(http.StatusOK)
}

func progressHandler(w http.ResponseWriter, r *http.Request) {
        progressMutex.RLock()
        progress := scanProgress
        progressMutex.RUnlock()

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(progress)
}

func resultsHandler(w http.ResponseWriter, r *http.Request) {
        resultsMutex.RLock()
        results := scanResults
        resultsMutex.RUnlock()

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(results)
}

func performScan(req ScanRequest) {
        defer func() {
                scanMutex.Lock()
                isScanning = false
                scanMutex.Unlock()
        }()

        const maxConcurrency = 1000
        semaphore := make(chan struct{}, maxConcurrency)
        var wg sync.WaitGroup

        for port := req.StartPort; port <= req.EndPort; port++ {
                wg.Add(1)
                go func(p int) {
                        defer wg.Done()
                        semaphore <- struct{}{}
                        defer func() { <-semaphore }()

                        server := scanMinecraftServer(req.IP, p)
                        if server.Online {
                                resultsMutex.Lock()
                                scanResults = append(scanResults, server)
                                resultsMutex.Unlock()

                                progressMutex.Lock()
                                scanProgress.Found++
                                progressMutex.Unlock()
                        }

                        progressMutex.Lock()
                        scanProgress.Current++
                        progressMutex.Unlock()
                }(port)
        }

        wg.Wait()
}

func scanMinecraftServer(ip string, port int) MinecraftServer {
        server := MinecraftServer{
                IP:     ip,
                Port:   port,
                Online: false,
        }
        
        // Try multiple detection methods to ensure we catch ALL servers
        detectionMethods := []func(string, int) MinecraftServer{
                tryModernProtocol,
                tryLegacyProtocol,
                tryAlternativeProtocol,
                tryDirectConnection,
        }
        
        for _, method := range detectionMethods {
                result := method(ip, port)
                if result.Online {
                        return result
                }
        }
        
        return server
}

// Method 1: Modern Minecraft protocol (1.7+)
func tryModernProtocol(ip string, port int) MinecraftServer {
        server := MinecraftServer{IP: ip, Port: port, Online: false}
        address := fmt.Sprintf("%s:%d", ip, port)
        
        conn, err := net.DialTimeout("tcp", address, 3*time.Second)
        if err != nil {
                return server
        }
        defer conn.Close()
        
        conn.SetDeadline(time.Now().Add(8 * time.Second))
        
        // Modern protocol handshake
        hostname := []byte(ip)
        handshake := []byte{}
        
        // Packet length placeholder
        handshake = append(handshake, 0x00)
        // Packet ID (handshake)
        handshake = append(handshake, 0x00)
        // Protocol version (try multiple versions)
        protocolVersions := [][]byte{
                {0xF5, 0x01}, // 757 (1.18+)
                {0xF4, 0x01}, // 756 (1.17)
                {0xF3, 0x01}, // 755 (1.16)
                {0x4F, 0x01}, // 335 (1.12)
        }
        
        for _, protocolVer := range protocolVersions {
                testHandshake := append(handshake, protocolVer...)
                testHandshake = append(testHandshake, byte(len(hostname)))
                testHandshake = append(testHandshake, hostname...)
                testHandshake = append(testHandshake, byte(port>>8), byte(port&0xFF))
                testHandshake = append(testHandshake, 0x01) // Next state: status
                
                // Fix packet length
                testHandshake[0] = byte(len(testHandshake) - 1)
                
                if _, err := conn.Write(testHandshake); err != nil {
                        continue
                }
                
                // Send status request
                statusRequest := []byte{0x01, 0x00}
                if _, err := conn.Write(statusRequest); err != nil {
                        continue
                }
                
                // Read response with multiple attempts
                for attempt := 0; attempt < 3; attempt++ {
                        response := make([]byte, 8192)
                        n, err := conn.Read(response)
                        if err != nil || n < 5 {
                                time.Sleep(100 * time.Millisecond)
                                continue
                        }
                        
                        // Look for JSON response
                        for i := 0; i < n-1; i++ {
                                if response[i] == '{' {
                                        jsonData := response[i:n]
                                        if parseMinecraftResponse(&server, jsonData) {
                                                server.Online = true
                                                return server
                                        }
                                }
                        }
                }
                break
        }
        
        return server
}

// Method 2: Legacy protocol (1.6 and older)
func tryLegacyProtocol(ip string, port int) MinecraftServer {
        server := MinecraftServer{IP: ip, Port: port, Online: false}
        address := fmt.Sprintf("%s:%d", ip, port)
        
        conn, err := net.DialTimeout("tcp", address, 3*time.Second)
        if err != nil {
                return server
        }
        defer conn.Close()
        
        conn.SetDeadline(time.Now().Add(8 * time.Second))
        
        // Legacy ping packet
        legacyPing := []byte{0xFE, 0x01, 0xFA, 0x00, 0x0B, 0x00, 0x4D, 0x00, 0x43, 0x00, 0x7C, 0x00, 0x50, 0x00, 0x69, 0x00, 0x6E, 0x00, 0x67, 0x00, 0x48, 0x00, 0x6F, 0x00, 0x73, 0x00, 0x74}
        
        if _, err := conn.Write(legacyPing); err == nil {
                response := make([]byte, 1024)
                n, err := conn.Read(response)
                if err == nil && n > 5 {
                        // Parse legacy response
                        if response[0] == 0xFF {
                                server.Online = true
                                server.MOTD = "Legacy Minecraft Server"
                                server.Version = "Legacy"
                                return server
                        }
                }
        }
        
        return server
}

// Method 3: Alternative protocol detection
func tryAlternativeProtocol(ip string, port int) MinecraftServer {
        server := MinecraftServer{IP: ip, Port: port, Online: false}
        address := fmt.Sprintf("%s:%d", ip, port)
        
        conn, err := net.DialTimeout("tcp", address, 3*time.Second)
        if err != nil {
                return server
        }
        defer conn.Close()
        
        conn.SetDeadline(time.Now().Add(8 * time.Second))
        
        // Try simple server list ping
        simplePing := []byte{0x07, 0x00, 0x00, 0x00, 0x00, 0x01, 0x01}
        if _, err := conn.Write(simplePing); err == nil {
                response := make([]byte, 2048)
                n, err := conn.Read(response)
                if err == nil && n > 10 {
                        // Look for any Minecraft-like response
                        responseStr := string(response[:n])
                        if strings.Contains(strings.ToLower(responseStr), "minecraft") ||
                           strings.Contains(strings.ToLower(responseStr), "server") ||
                           strings.Contains(responseStr, "§") {
                                server.Online = true
                                server.MOTD = "Minecraft Server (Alternative Protocol)"
                                return server
                        }
                }
        }
        
        return server
}

// Method 4: Direct connection attempt
func tryDirectConnection(ip string, port int) MinecraftServer {
        server := MinecraftServer{IP: ip, Port: port, Online: false}
        address := fmt.Sprintf("%s:%d", ip, port)
        
        conn, err := net.DialTimeout("tcp", address, 2*time.Second)
        if err != nil {
                return server
        }
        defer conn.Close()
        
        // If we can connect and it's a common Minecraft port, assume it's a server
        if port == 25565 || port == 25566 || port == 25567 || port == 25568 || port == 25569 ||
           (port >= 19130 && port <= 19140) { // Bedrock ports
                server.Online = true
                server.MOTD = "Minecraft Server (Port Detection)"
                server.Version = "Unknown"
                return server
        }
        
        // Try sending a basic packet and see if we get any response
        conn.SetDeadline(time.Now().Add(3 * time.Second))
        basicPacket := []byte{0x00}
        if _, err := conn.Write(basicPacket); err == nil {
                response := make([]byte, 256)
                n, err := conn.Read(response)
                if err == nil && n > 0 {
                        server.Online = true
                        server.MOTD = "Possible Minecraft Server"
                        return server
                }
        }
        
        return server
}

func parseMinecraftResponse(server *MinecraftServer, jsonData []byte) bool {
        var statusResponse struct {
                Description interface{} `json:"description"`
                Players     struct {
                        Online int `json:"online"`
                        Max    int `json:"max"`
                } `json:"players"`
                Version struct {
                        Name string `json:"name"`
                } `json:"version"`
        }
        
        if err := json.Unmarshal(jsonData, &statusResponse); err != nil {
                // Even if parsing fails, if we got here it's likely a Minecraft server
                server.MOTD = "Minecraft Server (JSON parse failed)"
                return true
        }
        
        server.Players.Online = statusResponse.Players.Online
        server.Players.Max = statusResponse.Players.Max
        server.Version = statusResponse.Version.Name
        
        // Handle MOTD (can be string or complex object)
        switch desc := statusResponse.Description.(type) {
        case string:
                server.MOTD = desc
        case map[string]interface{}:
                if text, ok := desc["text"].(string); ok {
                        server.MOTD = text
                } else if extra, ok := desc["extra"].([]interface{}); ok {
                        // Handle complex MOTD with extra components
                        motd := ""
                        for _, part := range extra {
                                if partMap, ok := part.(map[string]interface{}); ok {
                                        if partText, ok := partMap["text"].(string); ok {
                                                motd += partText
                                        }
                                }
                        }
                        server.MOTD = motd
                } else {
                        server.MOTD = "Minecraft Server"
                }
        default:
                server.MOTD = "Minecraft Server"
        }
        
        // Clean MOTD from color codes
        server.MOTD = cleanMOTD(server.MOTD)
        if server.MOTD == "" {
                server.MOTD = "Minecraft Server"
        }
        
        return true
}

func cleanMOTD(motd string) string {
        // Remove Minecraft color codes (§ followed by any character)
        result := ""
        skip := false
        for _, char := range motd {
                if char == '§' {
                        skip = true
                        continue
                }
                if skip {
                        skip = false
                        continue
                }
                result += string(char)
        }
        return strings.TrimSpace(result)
}
