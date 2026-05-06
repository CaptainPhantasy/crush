const { contextBridge, ipcRenderer } = require('electron');

contextBridge.exposeInMainWorld('electronAPI', {
    // App info
    getAppVersion: () => ipcRenderer.invoke('get-app-version'),
    getPlatform: () => ipcRenderer.invoke('get-platform'),
    getAppPath: () => ipcRenderer.invoke('get-app-path'),
    isPackaged: () => ipcRenderer.invoke('is-packaged'),
    getLocale: () => ipcRenderer.invoke('get-locale'),
    getProfile: () => ipcRenderer.invoke('get-profile'),

    // System
    openExternal: (url) => ipcRenderer.invoke('open-external', url),

    // Platform detection
    platform: process.platform,
    isMac: process.platform === 'darwin',
    isWindows: process.platform === 'win32',
    isLinux: process.platform === 'linux',

    // Electron versions
    versions: process.versions
});

console.log('[Floyd Desktop] Preload script loaded');
console.log('[Floyd Desktop] Platform:', process.platform);
