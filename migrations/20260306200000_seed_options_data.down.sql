DELETE FROM `options` WHERE `key` IN (
  'site_name', 'site_description', 'site_logo', 'site_favicon',
  'records_per_page', 'site_language', 'maintenance_mode',
  'smtp_host', 'smtp_port', 'smtp_username', 'smtp_password',
  'smtp_encryption', 'mail_from_name', 'mail_from_address',
  'storage_driver', 'storage_max_size', 'storage_allowed_types', 'storage_watermark_image',
  'login_max_attempts', 'login_lockout_duration', 'password_min_length',
  'password_require_uppercase', 'password_require_number', 'session_lifetime',
  'two_factor_enabled', 'allowed_ips',
  'theme_primary_color', 'theme_mode', 'sidebar_style', 'login_background',
  'show_breadcrumb', 'show_tabs', 'footer_text',
  'announcement_start', 'announcement_end', 'daily_report_time',
  'backup_time', 'last_maintenance', 'next_maintenance'
);
