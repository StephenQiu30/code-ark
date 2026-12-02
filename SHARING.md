# 开源与共享规范

English Summary: Original repository content is available under the existing MIT license. Keep its copyright and license when redistributing. Third-party software and images retain their own licenses. Share source templates and sanitized examples, never credentials or runtime data.

## 许可与复用

本仓库原创配置、文档与代码沿用 [MIT License](LICENSE)，保留现有 `Copyright (c) 2026 Stephen Qiu`。允许按该许可证使用、修改和再分发；复制或分发时按许可证保留版权及许可声明。贡献方式见 [CONTRIBUTING.md](CONTRIBUTING.md)。

Docker 镜像、第三方服务、SDK、上游 SQL、MediaCrawler 及其补丁涉及的上游内容遵循各自许可；仓库 MIT 不会将它们重新许可为 MIT。使用者按具体上游版本核对许可、署名、NOTICE、源码提供及其他适用义务。未确认可分发的第三方内容不纳入发行包。

引用外部片段、引入构建来源或分发第三方制品时，在对应服务或制品清单中记录：上游项目与来源链接、精确版本/提交、文件来源、许可证及必要声明、修改内容、制品校验和（实际产生后填写）。保留上游要求的许可/NOTICE 文件；不虚构“全部第三方均为 MIT”的声明。未来制品清单按 design/plan 实施，目前不宣称已完成第三方许可审计。

## 可以共享什么

| 内容 | 共享要求 |
| --- | --- |
| 仓库服务模板、文档、原创补丁 | 保留许可；说明来源、版本及本地修改 |
| `.env.example` 与教程示例 | 只用公开默认值、占位符和合成数据 |
| 问题复现步骤、系统与工具版本 | 可公开复现，不依赖私有网络或真实业务数据 |
| 必要错误摘要与诊断片段 | 逐项预览和脱敏，只保留定位所需信息 |
| 未来镜像/安装包 | 通过许可与制品验证后发行，注明平台/架构、版本、来源和实际校验和 |

## 不应共享什么

- 真实 `.env`、密码、Token、API Key、Cookie、私钥、认证头和连接字符串中的秘密。
- 数据库导出、绑定目录、命名卷内容、业务数据、模型文件与用户上传内容。
- 未检查的日志、`docker inspect` 原始输出、诊断包、终端截图及个人绝对路径。
- 本地下载缓存、调研缓存、构建目录或直接打包的完整工作区。

`.gitignore` 是基础排除规则，不代表自动脱敏或允许打包整个目录。已误提交秘密时应尽快撤销/轮换，并按 [安全政策](SECURITY.md) 报告；单纯删除文件不能撤销已泄露凭据。

## 共享与发行检查

1. 从跟踪源码和明确白名单选择文件，排除秘密、数据与缓存；不要复制正在运行的整个目录。公开示例使用合成值。
2. 核对第三方来源、许可和必要声明；在干净克隆中核对说明及依赖可获取性，不依赖维护者本机私有文件。
3. 标注真实状态：模板可获取、静态检查、真实服务通过、最终包通过分别说明。
4. 对实际发行文件记录版本、目标系统/CPU、校验和和验证证据。候选依赖可获取不等于联合构建或原生运行通过。
5. 回馈改进通过 Issue/PR；不得在公开附件中附带他人的业务数据或私有配置。

[返回项目首页](README.md) · [项目结构](PROJECT.md)
