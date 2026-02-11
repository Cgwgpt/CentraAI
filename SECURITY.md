# Security Policy

## Supported Versions / 受支持的版本

| Version | Supported          |
| ------- | ------------------ |
| 0.2.x   | ✅ Currently supported |
| 0.1.x   | ❌ No longer supported |

## Reporting a Vulnerability / 报告安全漏洞

If you discover a security vulnerability in 53AI Hub, please report it responsibly.

如果您发现 53AI Hub 中存在安全漏洞，请按以下方式负责任地报告。

### How to Report / 如何报告

1. **Email / 电子邮件**: Send details to [hub@53ai.com](mailto:hub@53ai.com?subject=[SECURITY]%20Vulnerability%20Report)
2. **Subject line / 邮件标题**: Include `[SECURITY]` prefix
3. **Details / 详细信息**: Include the following:
   - Description of the vulnerability / 漏洞描述
   - Steps to reproduce / 复现步骤
   - Potential impact / 潜在影响
   - Suggested fix (if any) / 修复建议（如有）

### Response Timeline / 响应时间

- **Acknowledgement / 确认收到**: Within 48 hours / 48 小时内
- **Initial assessment / 初步评估**: Within 5 business days / 5 个工作日内
- **Fix release / 修复发布**: Depends on severity / 视严重程度而定

### Severity Levels / 严重级别

| Level | Description | Response Target |
|-------|-------------|----------------|
| 🔴 Critical | Remote code execution, data breach | 24 hours |
| 🟠 High | Authentication bypass, privilege escalation | 3 days |
| 🟡 Medium | Information disclosure, CSRF | 7 days |
| 🟢 Low | Minor issues, best practice violations | Next release |

### Do NOT / 请勿

- ❌ Open a public GitHub issue for security vulnerabilities
- ❌ Exploit vulnerabilities in production environments
- ❌ Share vulnerability details before a fix is released

### Security Best Practices for Deployment / 部署安全最佳实践

1. **Change default passwords** / 修改所有默认密码
2. **Configure CORS whitelist** / 配置 CORS 域名白名单 (`CORS_ALLOWED_ORIGINS`)
3. **Use HTTPS** / 使用 HTTPS
4. **Do not expose database ports** / 不要暴露数据库端口到公网
5. **Rotate JWT secrets** / 定期轮换 JWT 密钥 (`JWT_SECRET`)
6. **Keep software updated** / 保持软件更新到最新版本

## Certifications / 合规认证

53AI has obtained:
- **ISO/IEC 27001:2022** – Information Security Management Systems
- **ISO 9001:2015** – Quality Management Systems
