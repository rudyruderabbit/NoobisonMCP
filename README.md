# NoobisonMCP

**The Ultimate AI-Driven Autonomous Unreal Engine 5.7 Development Server**

NoobisonMCP is a bridge that connects your AI assistant to your Unreal Engine 5.7 project. By using the Model Context Protocol (MCP), it gives your AI the ability to search for the latest Unreal Engine documentation, build your code, run tests, interact with the editor, and even generate 3D meshes for you — all automatically.

If you don't understand programming deeply, don't worry! This guide will walk you through exactly how to set everything up step-by-step.

---

## 🌟 What Can It Do?

- **Web Search**: The AI can actively search the internet for Unreal Engine 5.7 documentation and Epic Games forums if it doesn't know how to do something.
- **Project Building**: The AI can compile your project and run your tests automatically.
- **Editor Control**: The AI can add Blueprint nodes, wire pins together, capture screenshots of what you are looking at, and spawn objects in your world.
- **Easy to Run**: It uses a single lightweight Go program and a small Unreal Engine plugin. No heavy setups like Python or Node.js required!

---

## 🚀 Step-by-Step Installation Guide

Setting up NoobisonMCP involves three simple steps: 
1. Building the Go server.
2. Installing the Unreal Engine plugin.
3. Connecting the server to your AI.

### Step 1: Build the Go Server

You need to compile the server code into an `.exe` file so your computer can run it. 

1. Download and install [Go](https://go.dev/dl/). (Just download the Windows installer and click Next until it finishes).
2. Open your computer's terminal (Command Prompt or PowerShell).
3. Clone (download) this repository to your computer:
   ```bash
   git clone https://github.com/rudyruderabbit/NoobisonMCP.git
   ```
4. Move inside the downloaded folder:
   ```bash
   cd NoobisonMCP
   ```
5. Build the `.exe` file by running this command:
   ```bash
   go build -o noobison-mcp.exe ./cmd/noobison-mcp/main.go
   ```
   *You should now see a file named `noobison-mcp.exe` inside the folder.*

### Step 2: Install the Unreal Engine Plugin

Your Unreal Engine project needs a small plugin so the Go server can talk to it.

1. Open your computer's file explorer and go to your **Unreal Engine 5.7 Project folder** (where your `.uproject` file is located).
2. Look for a folder named `Plugins`. If it doesn't exist, **create a new folder and name it exactly `Plugins`**.
3. Go back to your downloaded `NoobisonMCP` repository. You will see a folder named `NoobisonMCP_Plugin`. 
4. **Copy the `NoobisonMCP_Plugin` folder** and **paste it inside your Unreal Engine project's `Plugins` folder**.
5. Go back to your Unreal Engine project folder. Right-click your `.uproject` file and select **"Generate Visual Studio project files"**.
6. Open your project in Visual Studio (or Rider), build it, and launch the Unreal Editor.
7. In the Unreal Editor, go to the top menu and click **Edit > Plugins**. Search for "NoobisonMCP" and make sure the checkbox is ticked to enable it.

### Step 3: Configure Your AI Agent

Now you must tell your AI (like Claude Code, Cursor, or another MCP-compatible AI) where to find `noobison-mcp.exe` and your project.

You will need to add the following code to your AI's configuration file. If your AI uses a file called `mcp_config.json`, open it and add this inside the `mcpServers` section:

```json
{
  "mcpServers": {
    "NoobisonMCP": {
      "command": "C:/path/to/where/you/downloaded/NoobisonMCP/noobison-mcp.exe",
      "args": [],
      "env": {
        "MCP_UNREAL_PROJECT": "C:/path/to/your/unreal/project/MyGame.uproject",
        "MCP_UNREAL_ENGINE": "C:/Program Files/Epic Games/UE_5.7"
      }
    }
  }
}
```

**IMPORTANT: You must replace the paths above with your own actual computer paths!**
- **`command`**: Change this to the exact location of the `noobison-mcp.exe` file you built in Step 1. (Use forward slashes `/`).
- **`MCP_UNREAL_PROJECT`**: Change this to the exact location of your `.uproject` file.
- **`MCP_UNREAL_ENGINE`**: Change this to the exact folder where Unreal Engine 5.7 is installed on your PC.

---

## 🛠️ How It Works (For the AI)

Once connected, your AI has access to powerful tools, including:

- **`search_ue_web` & `fetch_url_text`**: Allows the AI to read the latest Unreal Engine documentation directly from the internet.
- **`build_project` & `run_tests`**: Allows the AI to compile the game and verify that its code works.
- **`get_blueprint` & `add_blueprint_node`**: Allows the AI to view and edit Blueprint logic without you having to click anything.
- **`capture_viewport`**: Allows the AI to take screenshots of the editor to see what it is building.

---

## 🛡️ Security Warning

Because NoobisonMCP gives the AI full control to edit files and run commands on your project, **only run this on your own private, trusted computer.** 
- The connection is strictly locked to your own computer (`127.0.0.1`).
- Nobody from the outside internet can connect to your Unreal Engine.

---

## 🤝 Need Help?

If you run into issues, please check the issues tab on GitHub or open a new one. We are happy to help beginners get set up!
