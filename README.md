<p align="center"><img src="assets/covers/04-sms-verify-kit.jpg" alt="短信验证套件 项目封面" width="100%"></p>

<h1 align="center">SmsVerifyKit · 短信验证码工具包</h1>

<p align="center">让个人开发者 5 分钟接入手机号登录、注册与绑定</p>

<p align="center">
  <a href="https://smsverify.aike.ink">在线文档</a> ·
  <a href="LICENSE">MIT 许可</a>
</p>

## 简介

代码开源免费，短信走阿里云号码认证服务（PNVS，按量付费）。提供 PHP SDK、HTTP 网关与多语言示例，先用 CLI 把配置跑通，再接到自己的项目里。

费用构成：工具包免费（MIT）；阿里云短信认证约 ¥0.06/条起，以官方计费为准。

## 功能

- **一键配置**：`scripts/setup.sh` 交互式写入 AccessKey，`.env` 统一管理
- **CLI 自检**：`bin/sms-verify.php doctor` 检查配置，`send` 直接发码验证
- **多语言 SDK**：PHP、Node.js、Python、Go
- **HTTP 网关**：任意语言 POST 即可调用，支持 Docker 启动
- **场景预设**：login / register / bind_phone / change_phone / reset_password
- **系统模板**：开通阿里云短信认证即可用，无需自建签名

## 快速开始

```bash
git clone https://github.com/aiyangdie/sms-verify-kit.git
cd sms-verify-kit
bash scripts/setup.sh            # 交互式填 AccessKey
php bin/sms-verify.php doctor    # 检查配置
php bin/sms-verify.php send 13800138000 login
```

PHP 项目接入：

```php
$client = SmsVerifyKit\AliyunPnvsClient::fromEnv('/path/to/sms-verify-kit');
$client->send('13800138000', 'login');
$client->verify('13800138000', '1234');
```

HTTP 网关：

```bash
curl -X POST http://127.0.0.1:8080/v1/send \
  -H "Content-Type: application/json" \
  -d '{"phone":"13800138000","scene":"login"}'
```

## 项目结构

```
START_HERE.md      新手入口
bin/sms-verify.php CLI 测试工具
scripts/setup.sh   一键配置向导
sdk/               多语言 SDK
gateway/           HTTP 网关
docs/zh-CN/        中文文档（5 分钟上手、FAQ、阿里云开通、费用）
```

## 文档

| 文档 | 说明 |
|---|---|
| [START_HERE.md](START_HERE.md) | 新手从这里开始 |
| [beginner-5min.md](docs/zh-CN/beginner-5min.md) | 5 分钟逐步教程 |
| [faq.md](docs/zh-CN/faq.md) | 常见问题 |
| [aliyun-setup.md](docs/zh-CN/aliyun-setup.md) | 阿里云开通流程 |
| [pricing.md](docs/zh-CN/pricing.md) | 费用说明 |

## 许可证

MIT © 2026 aiyangdie ｜ aike1015@qq.com
