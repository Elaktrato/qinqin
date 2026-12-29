# Traditional Chinese glossary (qinqin, zh-Hant)

Taiwan conventions (臺灣正體/繁體, the wording of Taiwan software), Traditional characters only (never a Simplified
form, except a Simplified example the English itself shows, such as 简体字 or CL:个[ge4]). A browser in zh-TW, zh-HK
or zh-MO gets this catalogue (lib/i18n/negotiate.ts); the wording is Taiwan's, which Hong Kong and Macau readers also
read without trouble.

The catalogue started as a conversion of the reviewed zh-Hans catalogue with OpenCC `s2twp` (characters plus Taiwan
phrases), then reviewers who write Taiwan software Chinese checked every string against the English
(docs/i18n/zh-Hant/REVIEW.md). Follow the zh-Hans glossary (docs/i18n/zh-Hans/GLOSSARY.md) for everything this file
does not override; its terms, converted to Traditional characters, are right unless a row here or Taiwan usage says
otherwise.

Address the learner as 你 (never 您, the mails included); leave the pronoun out where Chinese does (儲存設定).
Sentences end in 。; labels, buttons, tabs and headings are short phrases without a full stop.

FSRS, Anki, PWA, qinqin, XP, HSK, JLPT, TOCFL, OCR, CSV, URL, API, SMTP, OIDC, dictionary, pack, font and licence
names stay as they are.

## Typography

- Full-width punctuation: ，。、：；？！（）. Quotes 「…」, a quote inside a quote 『…』 (never “…”); a book, video or
  text title in 《…》; a feature, button or setting name quoted in running text in 「…」 (點選「儲存」).
- A half-width space between Chinese and Latin letters, digits or a number `{argument}`: `{count} 張卡片`,
  `HSK 3 級`. No space next to full-width punctuation.
- Status lines end in a single `…` as in the English (載入中…, 儲存中…).
- Settings paths: 「設定」>「帳號」; "Settings → AI" = 「設定 → AI」.

## Taiwan wording (overrides of the converted zh-Hans terms)

| English | zh-Hant (Taiwan) | not |
|---|---|---|
| account (sign-in) | 帳號 | 賬戶, 帳戶 (帳戶 only for money) |
| sign in / sign out / sign up | 登入 / 登出 / 註冊 | 登錄, 退出登錄 |
| settings / set up | 設定 | 設置 |
| user | 使用者 | 用戶 |
| server | 伺服器 | 服務器 |
| data / database | 資料 / 資料庫 | 數據 |
| data pack / pack | 資料包 | 數據包 |
| file / folder | 檔案 / 資料夾 | 文件 (文件 = a document) |
| information / message | 資訊 / 訊息 | 信息 |
| network / online / offline | 網路 / 線上 / 離線 | 網絡, 在線 |
| default | 預設 | 默認 |
| search | 搜尋 | 搜索 |
| import / export | 匯入 / 匯出 | 導入, 導出 |
| upload / download | 上傳 / 下載 | |
| save / load / loading… | 儲存 / 載入 / 載入中… | 保存, 加載 |
| restore (backup) / undo | 還原 / 復原 | 恢復 |
| delete / remove / clear | 刪除 / 移除 / 清除 | |
| rename / edit | 重新命名 / 編輯 | 重命名 |
| click / tap | 點選 / 輕觸 | 點擊 |
| enable / disable (switch) | 開啟 / 關閉; state 已啟用 / 已停用 | |
| screen / display | 螢幕 / 顯示 | 屏幕 |
| video / audio | 影片 / 音訊 | 視頻, 音頻 |
| app / program / software | 應用程式 / 程式 / 軟體 | 應用, 軟件 |
| device | 裝置 | 設備 |
| storage | 儲存空間 | 存儲 |
| support (feature support) | 支援 | 支持 |
| print | 列印 | 打印 |
| project | 專案 | (項目 stays for "item") |
| item | 項目 | |
| key (API key, passkey, secret key) | API 金鑰 / 通行金鑰 / 金鑰 | 密鑰 |
| token (access token) | 存取權杖 | 令牌 |
| two-step sign-in / recovery code | 兩步驟驗證 / 復原碼 | |
| block / report (abuse) | 封鎖 / 檢舉 | 屏蔽, 舉報 |
| profile / profile picture | 個人檔案 / 大頭貼 | 個人資料, 頭像 |
| browser add-on | 瀏覽器擴充功能 | 擴展 |
| widget (home screen) | 小工具 | 小組件 |
| instance | 站台 / 你的伺服器 | 實例 |
| quality | 品質 | 質量 |
| optimise | 最佳化 | 優化 |
| dictionary | 詞典 (keep; Taiwan reads it, as in 辭典) | |
| cloze | 克漏字 | 填空 (填空 fine for "fill in") |
| speaking (card / practice) | 口說 | 口語 |
| plain / polite (Japanese forms) | 常體 / 敬體 | 簡體 (that means Simplified script here) |
| Bopomofo | 注音符號 | |
| heatmap | 熱度圖 | 熱力圖 |
| home page | 首頁 | 主頁 |
| push notifications | 推播通知 | 推送 |
| quiet hours | 勿擾時段 | 免打擾 |
| due (cards) | 待複習 | |
| deck / card / note | 牌組 / 卡片 / 筆記 | Anki zh-TW |
| Again / Hard / Good / Easy | 重來 / 困難 / 良好 / 簡單 | Anki zh-TW buttons |
| simplified / traditional (script switch) | 簡體 / 繁體 | |

Rows added while reviewing go into this table, with the decision in the last column.

## Settled in review round 1 (chunks agreed or the builder decided)

| English | zh-Hant (Taiwan) | not / note |
|---|---|---|
| type / kind (card type) | 類型 | 型別 (a programming type) |
| parameters (FSRS) | 參數 | 引數 |
| permissions | 權限 | 許可權 |
| review / approve (moderation, sign-up queue) / Moderation | 審核 / 內容審核 | 稽核 = audit only: 稽核記錄 (audit log) |
| publish / release (notes) | 發布 / 發行 (發行說明) | 釋出 |
| licence | 授權條款; "Data and licences" 資料與授權; "About and licences" 關於與授權 | 許可協議 |
| stated (licence, notice) | 聲明 | 宣告 |
| plan / schedule (noun) | 計畫 (複習計畫, 學習計畫, 古登堡計畫) / 排程 (scheduled backup) | 計劃 |
| current | 目前 | 當前 |
| reset | 重設 | 重置 |
| undo / revoke | 復原 / 撤銷 | |
| apply | 套用 | 應用 |
| optional (form field) | 選填 | 可選 |
| recognise (OCR, speech) | 辨識 | 識別 |
| generate (AI) | 產生 | 生成 |
| via / by means of | 透過 (通過 only for "pass") | |
| get / fetch | 取得 / 擷取 | 獲取 |
| sign-in session | 登入工作階段 | 會話 |
| email / email address | 電子郵件 / 電子郵件地址 | 郵箱 |
| web address / server address | 網址 / 位址 | 地址 (only in 電子郵件地址) |
| the learner's library (own books and texts) | 書櫃 | 資料庫 (= database) |
| the free libraries (Gutenberg, Aozora) | 免費書庫 / 書庫 | |
| highlight (reader) | 螢光標記; "highlighted" 醒目顯示 | 高亮 |
| grammar | 文法 (文法點, 文法課) | 語法 |
| week | 週 | 周 (the Zhou dynasty stays 周) |
| level (the learner's) | 程度; feature 水平自測 stays | 水平 |
| layout / navigation / section | 版面配置 / 導覽 / 區塊 | 佈局, 導航, 板塊 |
| popup | 彈出視窗 | 彈窗 |
| upvote / report | 按讚 / 檢舉; problem report 回報 | 點贊, 舉報 |
| assign (class work) | 指派 | 佈置 |
| AI agents | AI 代理 | 智慧體 |
| instance | 站台 | 例項 |
| Docker image | 映像檔 | 映象 |
| Japanese plain / polite forms | 常體 / 敬體 | 簡體 |
| vertical text | 直排 | 豎排 |
| Space key | 空白鍵 | 空格 |
| counters | notifications 則, records and results 筆, recordings 段 | |

## Settled in review round 2

| English | zh-Hant (Taiwan) | not / note |
|---|---|---|
| generate / AI-written | 產生 | 生成 |
| provider (AI, sign-in) | 供應商 | 服務商 |
| transcribe | 轉錄 | 轉寫 |
| word (vocabulary) / single character | 單字 / 單個漢字 | 單詞 |
| list | 清單 | 列表 |
| unavailable | 無法使用 | 不可用 |
| identity / role | 身分 | 身份 |
| data volume (Docker) | 資料磁碟區 | 資料卷 |
| problem report | 問題回報 (counter 則) | 問題報告 |
| dictionary correction | 勘誤 / 勘誤建議 | 糾錯 |
| change password / a change | 變更密碼 / 變更 | 修改密碼 |
| reset to default | 重設為預設 | |
| highlight (verb) | 加上螢光標記 (螢光標記 is the noun) | |
| policy (inactive accounts) | 原則 | 策略 |
| checksum | 總和檢查碼 | 校驗和 |
| software library | 函式庫 | 庫 |
| tense names | 現在式 / 過去式 / 未來式 | 現在時 |
| subject / predicate / object, accusative | 主詞 / 述語 / 受詞, 受格 | 主語, 賓格 |
| credits (Sources page) | 署名 | |
| Replace (button) | 取代 | 替換 |
| devices counter | 台 | 臺 |
