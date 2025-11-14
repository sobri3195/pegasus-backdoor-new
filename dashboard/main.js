// Pegasus Admin Dashboard - Electron Main Process
const { app, BrowserWindow, ipcMain, Menu } = require('electron');
const path = require('path');

let mainWindow;

function createWindow() {
  mainWindow = new BrowserWindow({
    width: 1400,
    height: 900,
    webPreferences: {
      nodeIntegration: false,
      contextIsolation: true,
      preload: path.join(__dirname, 'preload.js')
    },
    title: 'Pegasus Admin Dashboard',
    icon: path.join(__dirname, 'assets', 'icon.png')
  });

  mainWindow.loadFile('index.html');

  if (process.argv.includes('--dev')) {
    mainWindow.webContents.openDevTools();
  }

  mainWindow.on('closed', function () {
    mainWindow = null;
  });

  createMenu();
}

function createMenu() {
  const template = [
    {
      label: 'File',
      submenu: [
        {
          label: 'Settings',
          click: () => {
            mainWindow.webContents.send('navigate', 'settings');
          }
        },
        { type: 'separator' },
        {
          label: 'Exit',
          click: () => {
            app.quit();
          }
        }
      ]
    },
    {
      label: 'Agents',
      submenu: [
        {
          label: 'View All Agents',
          click: () => {
            mainWindow.webContents.send('navigate', 'agents');
          }
        },
        {
          label: 'Refresh',
          accelerator: 'CmdOrCtrl+R',
          click: () => {
            mainWindow.webContents.send('refresh-agents');
          }
        }
      ]
    },
    {
      label: 'Audit',
      submenu: [
        {
          label: 'View Audit Logs',
          click: () => {
            mainWindow.webContents.send('navigate', 'audit');
          }
        },
        {
          label: 'Export Logs',
          click: () => {
            mainWindow.webContents.send('export-logs');
          }
        }
      ]
    },
    {
      label: 'Compliance',
      submenu: [
        {
          label: 'Generate Report',
          click: () => {
            mainWindow.webContents.send('generate-compliance-report');
          }
        },
        {
          label: 'Data Deletion Requests',
          click: () => {
            mainWindow.webContents.send('navigate', 'compliance');
          }
        }
      ]
    },
    {
      label: 'Help',
      submenu: [
        {
          label: 'Documentation',
          click: () => {
            require('electron').shell.openExternal('https://docs.pegasus-admin.example.com');
          }
        },
        {
          label: 'About',
          click: () => {
            mainWindow.webContents.send('show-about');
          }
        }
      ]
    }
  ];

  const menu = Menu.buildFromTemplate(template);
  Menu.setApplicationMenu(menu);
}

app.on('ready', createWindow);

app.on('window-all-closed', function () {
  if (process.platform !== 'darwin') {
    app.quit();
  }
});

app.on('activate', function () {
  if (mainWindow === null) {
    createWindow();
  }
});

ipcMain.handle('get-app-version', () => {
  return app.getVersion();
});

ipcMain.handle('request-remote-access', async (event, agentId, reason) => {
  console.log(`Remote access requested for agent ${agentId}: ${reason}`);
  return { approved: true, sessionId: 'session-' + Date.now() };
});

ipcMain.handle('send-notification', async (event, title, message) => {
  console.log(`Notification: ${title} - ${message}`);
  return { sent: true };
});
