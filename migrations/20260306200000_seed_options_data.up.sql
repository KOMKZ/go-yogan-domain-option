INSERT INTO `options` (`key`, `value`, `group_type`, `component`, `component_params`, `created_at`, `updated_at`) VALUES

-- ========== 基本设置 (system) ==========
('site_name', 'Rong Admin', 'system', 'input', '{"label":"站点名称","description":"显示在浏览器标题和页面头部","placeholder":"请输入站点名称"}', NOW(3), NOW(3)),
('site_description', '企业级管理后台', 'system', 'textarea', '{"label":"站点描述","description":"SEO 和社交分享时使用的站点描述","placeholder":"请输入站点描述"}', NOW(3), NOW(3)),
('site_logo', '', 'system', 'image', '{"label":"站点 Logo","description":"建议尺寸 200×60，支持 PNG/SVG","accept":"image/png,image/svg+xml","maxSizeMB":2,"maxCount":1}', NOW(3), NOW(3)),
('site_favicon', '', 'system', 'image', '{"label":"站点图标","description":"浏览器标签页图标，建议 32×32 ICO/PNG","accept":"image/png,image/x-icon","maxSizeMB":1,"maxCount":1}', NOW(3), NOW(3)),
('records_per_page', '20', 'system', 'number', '{"label":"每页记录数","description":"列表页默认分页大小"}', NOW(3), NOW(3)),
('site_language', 'zh-CN', 'system', 'select', '{"label":"默认语言","description":"系统界面默认显示语言","options":[{"label":"简体中文","value":"zh-CN"},{"label":"English","value":"en-US"},{"label":"日本語","value":"ja-JP"}]}', NOW(3), NOW(3)),
('maintenance_mode', 'false', 'system', 'switch', '{"label":"维护模式","description":"开启后前台将显示维护页面，仅管理员可访问后台"}', NOW(3), NOW(3)),

-- ========== 邮件设置 (email) ==========
('smtp_host', '', 'email', 'input', '{"label":"SMTP 服务器","description":"邮件发送服务器地址","placeholder":"smtp.example.com"}', NOW(3), NOW(3)),
('smtp_port', '587', 'email', 'number', '{"label":"SMTP 端口","description":"常用端口: 25, 465(SSL), 587(TLS)"}', NOW(3), NOW(3)),
('smtp_username', '', 'email', 'input', '{"label":"SMTP 用户名","placeholder":"user@example.com"}', NOW(3), NOW(3)),
('smtp_password', '', 'email', 'input', '{"label":"SMTP 密码","description":"SMTP 认证密码或应用专用密码","placeholder":"••••••••"}', NOW(3), NOW(3)),
('smtp_encryption', 'tls', 'email', 'radio', '{"label":"加密方式","options":[{"label":"无","value":"none"},{"label":"SSL","value":"ssl"},{"label":"TLS","value":"tls"}]}', NOW(3), NOW(3)),
('mail_from_name', 'Rong Admin', 'email', 'input', '{"label":"发件人名称","placeholder":"System Notification"}', NOW(3), NOW(3)),
('mail_from_address', '', 'email', 'input', '{"label":"发件人地址","placeholder":"noreply@example.com"}', NOW(3), NOW(3)),

-- ========== 存储设置 (storage) ==========
('storage_driver', 'local', 'storage', 'select', '{"label":"存储驱动","description":"文件上传存储方式","options":[{"label":"本地存储","value":"local"},{"label":"阿里云 OSS","value":"oss"},{"label":"AWS S3","value":"s3"},{"label":"七牛云","value":"qiniu"}]}', NOW(3), NOW(3)),
('storage_max_size', '10', 'storage', 'number', '{"label":"上传大小限制(MB)","description":"单个文件最大上传大小"}', NOW(3), NOW(3)),
('storage_allowed_types', 'image/*,application/pdf,.doc,.docx,.xls,.xlsx', 'storage', 'textarea', '{"label":"允许的文件类型","description":"MIME 类型或扩展名，逗号分隔","placeholder":"image/*,application/pdf"}', NOW(3), NOW(3)),
('storage_watermark_image', '', 'storage', 'image', '{"label":"水印图片","description":"上传图片时自动添加的水印，建议透明 PNG","accept":"image/png","maxSizeMB":1,"maxCount":1}', NOW(3), NOW(3)),

-- ========== 安全设置 (security) ==========
('login_max_attempts', '5', 'security', 'number', '{"label":"最大登录尝试次数","description":"超过后账户将被临时锁定"}', NOW(3), NOW(3)),
('login_lockout_duration', '30', 'security', 'number', '{"label":"锁定时长(分钟)","description":"账户被锁定后的等待时间"}', NOW(3), NOW(3)),
('password_min_length', '8', 'security', 'number', '{"label":"密码最小长度"}', NOW(3), NOW(3)),
('password_require_uppercase', 'true', 'security', 'switch', '{"label":"要求大写字母","description":"密码必须包含至少一个大写字母"}', NOW(3), NOW(3)),
('password_require_number', 'true', 'security', 'switch', '{"label":"要求数字","description":"密码必须包含至少一个数字"}', NOW(3), NOW(3)),
('session_lifetime', '120', 'security', 'number', '{"label":"会话超时(分钟)","description":"用户无操作后自动登出的时间"}', NOW(3), NOW(3)),
('two_factor_enabled', 'false', 'security', 'switch', '{"label":"双因素认证","description":"启用后登录需要额外验证码"}', NOW(3), NOW(3)),
('allowed_ips', '', 'security', 'textarea', '{"label":"IP 白名单","description":"允许访问后台的 IP 地址，每行一个，留空不限制","placeholder":"192.168.1.0/24"}', NOW(3), NOW(3)),

-- ========== 外观设置 (appearance) ==========
('theme_primary_color', '#6b93f5', 'appearance', 'color', '{"label":"主题色","description":"系统主色调，影响按钮、链接等元素"}', NOW(3), NOW(3)),
('theme_mode', 'light', 'appearance', 'radio', '{"label":"主题模式","options":[{"label":"亮色","value":"light"},{"label":"暗色","value":"dark"},{"label":"跟随系统","value":"auto"}]}', NOW(3), NOW(3)),
('sidebar_style', 'light', 'appearance', 'select', '{"label":"侧边栏风格","options":[{"label":"亮色","value":"light"},{"label":"暗色","value":"dark"},{"label":"品牌色","value":"brand"}]}', NOW(3), NOW(3)),
('login_background', '', 'appearance', 'image', '{"label":"登录页背景","description":"登录页面自定义背景图，建议 1920×1080","accept":"image/*","maxSizeMB":5,"maxCount":1}', NOW(3), NOW(3)),
('show_breadcrumb', 'true', 'appearance', 'switch', '{"label":"显示面包屑","description":"页面顶部显示导航路径"}', NOW(3), NOW(3)),
('show_tabs', 'true', 'appearance', 'switch', '{"label":"显示标签页","description":"启用多标签页导航"}', NOW(3), NOW(3)),
('footer_text', '© 2026 Rong Admin. All rights reserved.', 'appearance', 'input', '{"label":"页脚文案","placeholder":"版权信息"}', NOW(3), NOW(3)),

-- ========== 运营设置 (operation) ==========
('announcement_start', '2026-03-01', 'operation', 'date', '{"label":"公告开始日期","description":"系统公告生效的起始日期"}', NOW(3), NOW(3)),
('announcement_end', '2026-12-31', 'operation', 'date', '{"label":"公告结束日期","description":"系统公告失效的结束日期"}', NOW(3), NOW(3)),
('daily_report_time', '09:00:00', 'operation', 'time', '{"label":"日报推送时间","description":"每日运营报告的推送时间"}', NOW(3), NOW(3)),
('backup_time', '03:00:00', 'operation', 'time', '{"label":"自动备份时间","description":"每日自动备份数据库的执行时间"}', NOW(3), NOW(3)),
('last_maintenance', '2026-03-06 02:00:00', 'operation', 'datetime', '{"label":"上次维护时间","description":"上次系统维护完成的时间"}', NOW(3), NOW(3)),
('next_maintenance', '2026-04-01 02:00:00', 'operation', 'datetime', '{"label":"下次维护计划","description":"下次计划维护的时间"}', NOW(3), NOW(3));
