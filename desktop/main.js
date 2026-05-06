const { app, BrowserWindow, ipcMain, shell } = require('electron');
const path = require('path');
const { spawn } = require('child_process');

let mainWindow;
let floydProcess = null;
let shuttingDown = false;

const isDev = process.env.NODE_ENV === 'development' || !app.isPackaged;

// Profile passed via --profile flag or FLOYD_PROFILE env var
const profileName = process.env.FLOYD_PROFILE || 'default';

function getFloydBinaryPath() {
    if (app.isPackaged) {
        return path.join(process.resourcesPath, 'bin', 'floyd');
    }
    // In development, use the test binary or system install
    return process.env.FLOYD_BINARY || 'floyd';
}

function startFloydBackend() {
    const binaryPath = getFloydBinaryPath();

    console.log(`[Floyd Desktop] Starting backend: ${binaryPath} --profile ${profileName}`);

    floydProcess = spawn(binaryPath, ['--profile', profileName, 'serve'], {
        cwd: app.isPackaged ? process.resourcesPath : app.getAppPath(),
        env: {
            ...process.env,
            FLOYD_DESKTOP_MODE: 'electron',
            FLOYD_PROFILE: profileName
        },
        stdio: 'pipe'
    });

    floydProcess.stdout.on('data', (data) => {
        try { console.log(`[Floyd] ${data.toString().trim()}`); } catch (e) { /* EPIPE during shutdown */ }
    });

    floydProcess.stderr.on('data', (data) => {
        try { console.error(`[Floyd Error] ${data.toString().trim()}`); } catch (e) { /* EPIPE during shutdown */ }
    });

    floydProcess.on('error', (error) => {
        console.error('[Floyd Desktop] Failed to start backend:', error);
    });

    floydProcess.on('exit', (code, signal) => {
        try { console.log(`[Floyd] Process exited with code ${code}, signal ${signal}`); } catch (e) { /* EPIPE */ }
        if (!shuttingDown && code !== 0 && code !== null) {
            try { console.error('[Floyd Desktop] Backend crashed, restarting in 2s...'); } catch (e) { /* EPIPE */ }
            setTimeout(startFloydBackend, 2000);
        }
    });

    // Give backend time to start
    return new Promise((resolve) => {
        setTimeout(resolve, 2000);
    });
}

function createWindow() {
    mainWindow = new BrowserWindow({
        width: 1400,
        height: 900,
        minWidth: 1024,
        minHeight: 768,
        backgroundColor: '#0f172a',
        show: false,
        titleBarStyle: 'hiddenInset',
        webPreferences: {
            nodeIntegration: false,
            contextIsolation: true,
            preload: path.join(__dirname, 'preload.js'),
            webSecurity: true
        }
    });

    mainWindow.once('ready-to-show', () => {
        mainWindow.show();
        if (isDev) {
            mainWindow.webContents.openDevTools();
        }
    });

    // Load the app
    if (isDev) {
        mainWindow.loadURL('http://localhost:5173');
    } else {
        mainWindow.loadFile(path.join(__dirname, 'index.html'));
    }

    mainWindow.on('closed', () => {
        mainWindow = null;
    });

    // Open external links in browser
    mainWindow.webContents.setWindowOpenHandler(({ url }) => {
        shell.openExternal(url);
        return { action: 'deny' };
    });
}

// App lifecycle
app.whenReady().then(async () => {
    await startFloydBackend();
    createWindow();

    app.on('activate', () => {
        if (BrowserWindow.getAllWindows().length === 0) {
            createWindow();
        }
    });
});

app.on('window-all-closed', () => {
    if (process.platform !== 'darwin') {
        app.quit();
    }
});

app.on('before-quit', () => {
    shuttingDown = true;
    if (floydProcess) {
        floydProcess.kill('SIGTERM');
    }
});

// IPC handlers
ipcMain.handle('get-app-version', () => app.getVersion());
ipcMain.handle('get-platform', () => process.platform);
ipcMain.handle('get-app-path', () => app.getAppPath());
ipcMain.handle('is-packaged', () => app.isPackaged);
ipcMain.handle('get-locale', () => app.getLocale());
ipcMain.handle('get-profile', () => profileName);
ipcMain.handle('open-external', async (event, url) => {
    await shell.openExternal(url);
});

if (isDev) {
    app.commandLine.appendSwitch('ignore-certificate-errors');
}
