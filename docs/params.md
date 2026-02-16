# Bark CLI 参数速查表 / Bark CLI Quick Reference

必选与全文参数名称需与 Bark 官方一致，区分大小写。

- --title          推送标题（必填）
- --subtitle       推送副标题
- --body           推送内容
- --markdown       推送内容（支持基础 Markdown；若传此字段则忽略 body）
- --device_key     设备 key（与 device_keys 二选一必填）
- --device_keys    批量推送的 key 数组，格式为 JSON 字符串，如 ["k1","k2"]
- --level          推送中断级别：critical / active / timeSensitive / passive
- --volume         重要警告音量，0–10，默认 5
- --badge          角标数字
- --call           传 1 时铃声循环
- --autoCopy       传 1 时自动复制
- --copy           指定复制的内容
- --sound          铃声名称
- --icon           自定义图标 URL
- --image          推送图片 URL
- --group          消息分组
- --ciphertext     加密推送密文
- --isArchive      传 1 保存推送，其余不保存，不传按 App 内设置
- --url            点击跳转 URL（支持 URL Scheme 与 Universal Link）
- --action         传 none 时不弹窗
- --id             更新通知用的唯一字符串 ID
- --delete         传 1 时删除通知，需同时传 --id
- --server         Bark 服务器地址（必填，示例： http://123/）
- --verbose        打印完整请求与响应详情

环境变量：
- BARK_TIMEOUT    请求超时时间（秒），默认 10
- BARK_PROXY      HTTP(S) 代理，示例：http://127.0.0.1:7890

示例：
```
bark-cli --title "123" --body "321" --device_key "abc" --server "http://example.com/"
```

--- 

Names and descriptions must match Bark official docs (case-sensitive).

- --title          Push title (required)
- --subtitle       Subtitle
- --body           Content
- --markdown       Markdown content; if set, ignores body
- --device_key     Device key (required if device_keys not provided)
- --device_keys    Array of keys as JSON, e.g. ["k1","k2"]
- --level          Interruption level: critical / active / timeSensitive / passive
- --volume         Alert volume 0–10, default 5
- --badge          Badge number
- --call           Set 1 to loop ringtone
- --autoCopy       Set 1 to auto copy
- --copy           Copy content
- --sound          Ringtone name
- --icon           Icon URL
- --image          Image URL
- --group          Message group
- --ciphertext     Encrypted payload (pass-through)
- --isArchive      Set 1 to archive
- --url            Click URL (URL Scheme / Universal Link)
- --action         none to suppress popup
- --id             Unique ID for updating notifications
- --delete         Set 1 to delete notification (requires --id)
- --server         Bark server URL (required, e.g., http://123/)
- --verbose        Verbose logging

Env:
- BARK_TIMEOUT    Request timeout (seconds), default 10
- BARK_PROXY      HTTP(S) proxy, e.g., http://127.0.0.1:7890
