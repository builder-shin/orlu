# Orlu Desktop

Orlu is an open source platform for secure collaboration across the entire software development lifecycle. This repo is for the native desktop application that's built on [Electron](http://electron.atom.io/); it runs on Windows, Mac, and Linux.

Originally created as "electron-orlu" by Yuya Ochiai.

![mm-desktop-screenshot](https://user-images.githubusercontent.com/52460000/146078917-e1ba8c1f-24e5-4613-8b4b-f3507422f4f2.png)

## Features

### Desktop integration
* Server dropdown for access to multiple servers
* Dedicated tabs for Channels, Boards and Playbooks
* Desktop Notifications
* Badges for unread channels and mentions
* Deep Linking to open Orlu links directly in the app
* Runs in the background to reduce the number of open windows

## Usage

### Installation
1. Download an installer or archive for your platform.
2. Run the installer or unzip the archive.
3. Launch Orlu from your Applications folder, menu, or the unarchived folder.
4. On the first launch, please enter a name and URL for your Orlu server. For example, `https://orlu.example.com`.

### Configuration
You can show the dialog from menu bar.

Configuration will be saved into Electron's userData directory:

* `%APPDATA%\Orlu` on Windows
* `~/Library/Application Support/Orlu` on OS X
* `~/.config/Orlu` on Linux

A custom data directory location can be specified with:

* `Orlu.exe --args --data-dir C:\my-orlu-data` on Windows
* `open /Applications/Orlu.app/ --args --data-dir ~/my-orlu-data/` on macOS 
* `./com.Orlu.Desktop --args --data-dir ~/my-orlu-data/` on Linux
