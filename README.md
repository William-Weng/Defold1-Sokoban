# Defold1-Sokoban (倉庫番)

使用 **Defold 1.13+** 與 **Lua** 開發的經典推箱子（Sokoban）益智遊戲。本專案為 [Godot4-Sokoban](https://github.com/William-Weng/Godot4-Sokoban) 的跨引擎移植與並列實作版本，展示在輕量級 2D 引擎下的純資料驅動網格邏輯與極致打包體積。

https://github.com/user-attachments/assets/ec33739c-3497-4f8e-b920-f098eaf4f4ad

## 🔗 跨引擎對照專案
* **Godot 4 版本**：[William-Weng/Godot4-Sokoban](https://github.com/William-Weng/Godot4-Sokoban)

## ✨ 遊戲特色
* **經典推箱子玩法**：支援網格移動、箱子推動判定與目標點狀態切換。
* **標準 XSB 關卡系統**：直接讀取純文字 `.xsb` 關卡檔，自動解析牆壁、箱子、目標點與玩家位置，並透過 **Flood Fill（洪水填充演算法）** 自動鋪設室內地板。
* **四方向走路動畫**：支援上、下、左、右四個方向的動態圖集（Atlas）角色動畫與轉向。
* **悔棋與最佳步數紀錄**：內建無限步數悔棋（Undo）堆疊，並透過 `sys.save` / `sys.load` 自動儲存每關的最佳過關步數。
* **多平台操作支援**：同時支援鍵盤方向鍵 / WASD，以及行動裝置與滑鼠的滑動手勢（Swipe）操作。
* **完整音效與音樂流程**：包含標題畫面、移動與推箱音效、過關提示音，以及全破關卡時等待通關樂曲（`ending.ogg`）播放完畢的儀式感設計。
* **繁體中文字型支援**：內建中文字型設定（支援 jf open 粉圓體），完整顯示中文介面與全形標點符號。

## 🎮 操作方式

| 按鍵 / 手勢 | 功能說明 |
| :--- | :--- |
| **方向鍵 / W A S D / 畫面滑動** | 向上、下、左、右移動角色與推箱子 |
| **Z / Backspace** | 悔棋（退回上一步） |
| **R** | 重新開始當前關卡 |
| **空白鍵 / Enter / 點擊畫面** | 開始遊戲 / 進入下一關 |

## 📂 專案結構

```text
Defold-Sokoban/
├── assets/                 # 圖片圖集 (.atlas)、音效 (.ogg/.wav) 與字型 (.font)
├── levels/                 # 標準 XSB 格式關卡純文字檔 (level_01.xsb ~ ...)
├── main/                   # 主場景集合 (main.collection)、標題與遊戲 GUI
├── scripts/                # Lua 核心遊戲邏輯、關卡解析與資料狀態管理
├── game.project            # Defold 專案設定檔
└── .gitignore              # Git 忽略清單
```

## 🛠️ 開發環境與執行方式
1. 下載並安裝 [Defold Editor](https://defold.com)（建議版本 **1.13.0** 或以上）。
2. 複製或下載本專案至本機：
   ```bash
   git clone https://github.com/William-Weng/Defold1-Sokoban.git
   ```
3. 開啟 Defold Editor，選擇 `Open Project` 並載入專案資料夾內的 `game.project`。
4. 按下快捷鍵 `Ctrl + B`（macOS 為 `Cmd + B`）即可建置並執行遊戲。

## 📊 Defold vs. Godot 4 實作架構對照

| 比較項目 | Defold1-Sokoban (本專案) | Godot4-Sokoban |
| :--- | :--- | :--- |
| **開發語言** | Lua (LuaJIT) | GDScript |
| **碰撞與移動判定** | 純 Lua 二維網格陣列查表 | 節點系統 + `RayCast2D` |
| **物件生成方式** | `factory.create()` 動態工廠 | `PackedScene.instantiate()` |
| **場景切換架構** | `collectionproxy` 動態載入/卸載 | `SceneTree.change_scene_to_file()` |
| **存檔機制** | 內建 `sys.save()` / `sys.load()` | `ConfigFile` / `FileAccess` |

## 📄 授權條款
本專案採用 MIT License 授權，歡迎自由學習、修改與分享。
