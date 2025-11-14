// Preload script for Electron
// Exposes safe APIs to the renderer process

const { contextBridge, ipcRenderer } = require('electron');

contextBridge.exposeInMainWorld('pegasus', {
    getAppVersion: () => ipcRenderer.invoke('get-app-version'),
    
    requestRemoteAccess: (agentId, reason) => 
        ipcRenderer.invoke('request-remote-access', agentId, reason),
    
    sendNotification: (title, message) => 
        ipcRenderer.invoke('send-notification', title, message),
    
    onNavigate: (callback) => 
        ipcRenderer.on('navigate', (event, page) => callback(page)),
    
    onRefreshAgents: (callback) => 
        ipcRenderer.on('refresh-agents', callback),
    
    onExportLogs: (callback) => 
        ipcRenderer.on('export-logs', callback),
});
