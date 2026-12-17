---
owner: @esengine
backup: @SivanCola
status: active
reviewed: 2026-12-17
---

# dsh-plugin-reasonix

English | [中文](#中文)

[Website](https://reasonix.io) · [Documentation](../../docs/DSH.md) · [Source](../../README.md)

Use [Reasonix](../../README.md) as a subagent in [DeepSeek Harness](https://github.com/deepseek-ai/deepseek-harness) (`dsh`). The package is configuration only: one patch layer that points Harness's `subagent-acp` provider at `reasonix acp` and exposes it to the model as a `reasonix` tool. It contains no code.

## Before you install

1. Install Reasonix and run `reasonix setup` once on the same machine. Reasonix reads its provider key from its own home, not from environment variables, so Harness cannot pass one.
2. Make sure `reasonix` is on the `PATH` of the process that runs `dsh`.

## Install

```sh
dsh plugin --profile <profile> add github:esengine/DeepSeek-Reasonix#path:/integrations/dsh-plugin
```

The package is not on npm; `pnpm` installs the `integrations/dsh-plugin` subdirectory of this repository (the `path:` selector, see [pnpm package sources](https://pnpm.io/package-sources)). From a local checkout, pass the directory directly:

```sh
dsh plugin --profile <profile> add file:<absolute path to the repository>/integrations/dsh-plugin
```

## After installing: switch it on

An installed plugin starts **off**. Open its page in the DSH Web UI and turn the switch on.

- The switch and both components must read Running. Turning it on in a running `dsh web` is enough: the next new session has the `reasonix` tool. Restart `dsh` only if it is still missing.
- While it is off the model may run `reasonix -p` in its own shell.
- That looks like a delegation and is not one: there is no subagent, and the permission policy below does not apply.

## What it changes

| Row | Effect |
| --- | --- |
| `subagent-acp-reasonix` | Spawns `reasonix acp` for each delegation; `permission: reject`. |
| `tool-subagent-reasonix` | Adds the `reasonix` tool (`prompt`, `description`, optional `cwd`); `maxDepth: provider-managed`, which the provider requires. |

## Permissions

- `permission: reject` is the default. Every approval card Reasonix raises is declined, so the child can read and research but cannot write files or run commands that need approval.
- `permission: allow` makes Harness accept every card automatically. The delegated task can then do anything Reasonix's tools can do in that workspace.
- Change the policy only in your own `cordis.patch.yml`, for a task and workspace you would approve wholesale.

Details, what the parent receives, and limits: [Using Reasonix from DeepSeek Harness](../../docs/DSH.md).

## Versions

This release (`0.2.0`) declares `engines.dsh: ">=0.3.0-rc.2"` and depends on `@deepseek-ai/dsh-subagent-acp: ">=0.3.0-rc.2"`.

- Verified to install and compose on `dsh` 0.3.0-rc.2, where it resolves the provider at `0.3.0-rc.2`; older `0.2.x` dsh releases are refused as incompatible.
- If you install the provider manually, its version must match your `dsh` version (`dsh --version`).

---

## 中文

[官网](https://reasonix.io) · [文档](../../docs/DSH.md) · [源码](../../README.md)

把 [Reasonix](https://github.com/esengine/DeepSeek-Reasonix) 作为子智能体接入 [DeepSeek Harness](https://github.com/deepseek-ai/deepseek-harness)（`dsh`）。本包只有配置，没有代码：一层补丁，让 Harness 的 `subagent-acp` 提供方去启动 `reasonix acp`，并以 `reasonix` 工具的形式暴露给模型。

**安装前**

1. 在同一台机器上安装 Reasonix 并运行一次 `reasonix setup`。Reasonix 只从自己的主目录读取模型密钥，不读环境变量，所以 Harness 无法替它传密钥。
2. 保证运行 `dsh` 的进程的 `PATH` 里有 `reasonix`。

**安装**

```sh
dsh plugin --profile <profile> add github:esengine/DeepSeek-Reasonix#path:/integrations/dsh-plugin
```

包不在 npm 上：`pnpm` 通过 `path:` 选择器安装本仓库的 `integrations/dsh-plugin` 子目录（见 [pnpm package sources](https://pnpm.io/package-sources)）。从本地检出安装时也可以直接传目录：

```sh
dsh plugin --profile <profile> add file:<仓库绝对路径>/integrations/dsh-plugin
```

**安装后：打开开关**

插件装好后默认是“关闭”的。到 DSH Web 界面的插件页打开它的开关。

- 开关和两个组件都显示 Running 才算生效。在运行中的 `dsh web` 里直接打开就够了，下一个新会话里就有 `reasonix` 工具；仍然没有再重启 `dsh`。
- 没打开时，模型可能改在自己的 shell 里直接运行 `reasonix -p`。
- 这看起来像委派，其实不是：没有子智能体，下面的权限策略也不起作用。

**权限**

- 默认 `permission: reject`：Reasonix 弹出的每个审批卡都会被拒绝，子智能体只能读和调研，不能写文件或执行需要批准的命令。
- `permission: allow` 会让 Harness 自动同意所有审批卡，被委派的任务可以在该工作区里做 Reasonix 工具能做的任何事。
- 只在你自己的 `cordis.patch.yml` 里，为你愿意整体放行的任务和工作区才改成 `allow`。

详细说明见 [Using Reasonix from DeepSeek Harness](../../docs/DSH.md)。

**版本**：本版本（`0.2.0`）声明 `engines.dsh: ">=0.3.0-rc.2"`，依赖 `@deepseek-ai/dsh-subagent-acp: ">=0.3.0-rc.2"`。已验证可在 `dsh` 0.3.0-rc.2 上安装并合成配置，会解析到 `0.3.0-rc.2` 的提供方；更旧的 `0.2.x` dsh 会被判定为不兼容而拒绝。如果手动安装提供方，其版本必须与你的 `dsh` 版本（`dsh --version`）一致。
