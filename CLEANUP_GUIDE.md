# 🧹 清理脚本使用指南

## 📋 概述

`cleanup.py` 是一个专为DAG生成器设计的清理工具，可以帮助您快速清理实验过程中生成的各种数据文件，保持工作目录整洁。

## 🚀 快速开始

### 基本使用

```bash
# 查看当前目录状态
python3 cleanup.py status

# 启动交互式清理模式
python3 cleanup.py

# 查看帮助信息
python3 cleanup.py --help
```

## 🎯 清理选项

### 1. 分类清理

```bash
# 清理生成的工作流目录
python3 cleanup.py workflows

# 清理演示和测试数据
python3 cleanup.py demo

# 清理结果文件 (Excel、报告等)
python3 cleanup.py results

# 清理可视化文件 (PNG、PDF等)
python3 cleanup.py visual

# 清理临时文件
python3 cleanup.py temp

# 全面清理 (除核心文件外的所有内容)
python3 cleanup.py all
```

### 2. 交互式模式

运行 `python3 cleanup.py` 进入交互式菜单：

```
🧹 DAG生成器清理工具
========================================
1. 📁 清理生成的工作流
2. 🧪 清理演示数据
3. 📊 清理结果文件
4. 🖼️ 清理可视化文件
5. 🗑️ 清理临时文件
6. 🧽 全面清理
7. 📋 查看当前状态
0. 🚪 退出

请选择操作 (0-7):
```

## 📂 清理内容详解

### 🔧 受保护的核心文件
以下文件永远不会被清理：
- `dag_generator.py` - 核心DAG生成器
- `scheduler_tester.py` - 调度算法测试器
- `comprehensive_evaluator.py` - 大规模评估系统
- `demo.py` - 演示脚本
- `generate_samples.py` - 批量生成脚本
- `README.md` - 使用文档
- `SOLUTION_SUMMARY.md` - 解决方案总结
- `requirements.txt` - Python依赖
- `cleanup.py` - 清理脚本本身

### 📁 可清理的内容

#### 1. 工作流数据 (`workflows`)
- `sample_workflows_*` - 示例工作流目录
- `generated_workflows*` - 生成的工作流目录
- `test_workflows_*` - 测试工作流目录

#### 2. 演示数据 (`demo`)
- `demo_output*` - 演示输出目录
- `test_output*` - 测试输出目录

#### 3. 结果文件 (`results`)
- `*.xlsx` - Excel结果文件
- `*_report_*.txt` - 文本报告文件
- `*_summary_*.txt` - 摘要文件
- `batch_test_results.*` - 批量测试结果
- `test_results_*.xlsx` - 测试结果Excel
- `evaluation_*.txt` - 评估文件

#### 4. 可视化文件 (`visual`)
- `*.png` - PNG图像文件
- `*.jpg`, `*.jpeg` - JPEG图像文件
- `*.pdf` - PDF文档
- `*_visualization.*` - 可视化文件
- `*_dag.*` - DAG图形文件

#### 5. 临时文件 (`temp`)
- `*.tmp`, `*.temp` - 临时文件
- `*.log` - 日志文件
- `__pycache__` - Python缓存目录
- `*.pyc` - Python字节码文件
- `.DS_Store` - macOS系统文件

## 💡 使用技巧

### 实验工作流建议

1. **实验前**：运行 `python3 cleanup.py status` 查看当前状态
2. **实验中**：根据需要生成数据
3. **实验后**：使用分类清理保留重要结果
4. **重新开始**：使用 `python3 cleanup.py all` 全面清理

### 常用命令组合

```bash
# 查看状态 -> 清理工作流 -> 重新生成
python3 cleanup.py status
python3 cleanup.py workflows
python3 generate_samples.py

# 保留结果文件，清理其他内容
python3 cleanup.py workflows
python3 cleanup.py demo
python3 cleanup.py visual
python3 cleanup.py temp

# 快速全面清理
python3 cleanup.py all
```

## 🔍 状态查看

使用 `python3 cleanup.py status` 可以查看：

- ✅ **核心文件列表** - 显示所有受保护的文件及其大小
- 📁 **生成的目录** - 列出所有可清理的目录及其大小
- 📄 **结果文件** - 显示所有结果文件及其大小

## ⚠️ 注意事项

1. **数据安全**：清理操作不可逆，请确保重要数据已备份
2. **全面清理**：使用 `all` 选项时会有确认提示
3. **文件保护**：核心Python脚本和文档文件不会被误删
4. **大小显示**：所有文件和目录都会显示占用空间大小

## 🛠️ 故障排除

### 常见问题

**Q: 清理脚本无法运行？**
A: 确保Python3已安装，并且脚本有执行权限：
```bash
chmod +x cleanup.py
python3 cleanup.py --help
```

**Q: 某些文件无法删除？**
A: 可能是权限问题或文件正在使用中，检查文件权限和关闭相关程序。

**Q: 误删了重要文件？**
A: 核心文件受保护不会被删除，其他数据可以通过重新运行生成脚本恢复。

## 📝 示例场景

### 场景1：清理实验数据
```bash
# 查看当前状态
python3 cleanup.py status

# 清理工作流数据，保留结果
python3 cleanup.py workflows

# 重新生成新的工作流
python3 generate_samples.py
```

### 场景2：准备新实验
```bash
# 全面清理
python3 cleanup.py all

# 验证清理结果
python3 cleanup.py status

# 开始新实验
python3 demo.py
```

### 场景3：定期维护
```bash
# 清理临时文件和可视化文件
python3 cleanup.py temp
python3 cleanup.py visual

# 保留核心结果数据
python3 cleanup.py status
```

---

**💡 提示**: 将 `cleanup.py` 添加到您的实验工作流中，可以大大提高实验效率和目录整洁度！
