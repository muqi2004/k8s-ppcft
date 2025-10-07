# 🎯 可配置DAG生成器使用指南

## 📋 概述

`configurable_generator.py` 是一个强大的可配置DAG工作流批量生成器，支持：
- ✅ **自定义工作流类型和数量**
- ✅ **多种规模模板** (小/中/大规模)
- ✅ **预设配置** (快速测试、综合测试等)
- ✅ **交互式配置模式**
- ✅ **命令行参数控制**

## 🚀 快速开始

### 基本使用

```bash
# 使用默认配置 (4种类型, 各1个, 中等规模)
python3 configurable_generator.py

# 查看帮助信息
python3 configurable_generator.py --help
```

## 🎯 使用方式

### 1. 预设配置模式

```bash
# 快速测试 (3种类型, 各1个, 小规模)
python3 configurable_generator.py --preset quick_test

# 综合测试 (6种类型, 各2个, 中规模)
python3 configurable_generator.py --preset comprehensive

# 研究论文 (7种类型, 各3个, 大规模)
python3 configurable_generator.py --preset research_paper

# 算法对比 (3种类型, 各5个, 中规模)
python3 configurable_generator.py --preset algorithm_comparison
```

### 2. 自定义参数模式

```bash
# 指定工作流类型和数量
python3 configurable_generator.py --types fan_out pipeline tree --count 3

# 指定规模模板
python3 configurable_generator.py --scale large --count 2

# 指定输出目录
python3 configurable_generator.py --output my_workflows --count 1

# 设置随机种子 (保证可重现)
python3 configurable_generator.py --seed 42 --count 2

# 组合使用
python3 configurable_generator.py --types tree diamond complex --count 2 --scale large --output large_test --seed 123
```

### 3. 交互式模式

```bash
# 启动交互式配置
python3 configurable_generator.py --interactive
```

交互模式提供友好的菜单界面：
```
🎯 交互式工作流生成器
==================================================
📋 选择配置模式:
1. 快速测试 (3种类型, 各1个, 小规模)
2. 综合测试 (6种类型, 各2个, 中规模)
3. 研究论文 (7种类型, 各3个, 大规模)
4. 算法对比 (3种类型, 各5个, 中规模)
5. 自定义配置

请选择 (1-5):
```

## 📊 配置详解

### 工作流类型 (10种)

| 类型 | 说明 | 特点 |
|------|------|------|
| `fan_out` | 扇出型 | 一个入口任务，多个并行分支 |
| `fan_in` | 扇入型 | 多个并行任务，一个汇聚任务 |
| `pipeline` | 流水线型 | 线性依赖链 |
| `diamond` | 菱形型 | 分支后汇聚的结构 |
| `tree` | 树型 | 层次化分支结构 |
| `layered` | 分层型 | 多层并行结构 |
| `complex` | 复杂型 | 复杂依赖关系 |
| `montage` | Montage工作流 | 天文图像处理 |
| `cybershake` | CyberShake工作流 | 地震模拟 |
| `epigenomics` | 表观基因组学 | 生物信息学 |

### 规模模板

| 规模 | 任务数范围 | 处理器数范围 | 通信基础范围 | 适用场景 |
|------|------------|--------------|--------------|----------|
| `small` | 5-10 | 2-4 | 10-30 | 快速测试、调试 |
| `medium` | 10-20 | 3-6 | 20-50 | 常规实验、对比 |
| `large` | 20-40 | 4-8 | 30-80 | 大规模评估、论文 |

### 预设配置详情

#### 1. `quick_test` - 快速测试
- **类型**: fan_out, pipeline, diamond
- **数量**: 每种1个
- **规模**: small
- **总计**: 3个工作流
- **用途**: 快速验证系统功能

#### 2. `comprehensive` - 综合测试
- **类型**: fan_out, fan_in, pipeline, diamond, tree, layered
- **数量**: 每种2个
- **规模**: medium
- **总计**: 12个工作流
- **用途**: 全面的算法性能评估

#### 3. `research_paper` - 研究论文
- **类型**: fan_out, pipeline, diamond, tree, layered, montage, cybershake
- **数量**: 每种3个
- **规模**: large
- **总计**: 21个工作流
- **用途**: 学术研究、论文实验

#### 4. `algorithm_comparison` - 算法对比
- **类型**: tree, diamond, complex
- **数量**: 每种5个
- **规模**: medium
- **总计**: 15个工作流
- **用途**: 专门的算法性能对比

## 🎯 实际使用示例

### 场景1：快速验证新算法

```bash
# 生成少量测试数据
python3 configurable_generator.py --preset quick_test

# 进入生成的目录
cd workflows_small_*

# 启动调度器并测试
# (在另一个终端启动调度器API)
python3 ../scheduler_tester.py
```

### 场景2：论文实验数据

```bash
# 生成大规模实验数据
python3 configurable_generator.py --preset research_paper --output paper_experiments

# 查看生成结果
ls paper_experiments/
```

### 场景3：特定类型深度测试

```bash
# 专门测试树型和复杂型工作流
python3 configurable_generator.py --types tree complex --count 10 --scale large --output tree_complex_study

# 设置种子保证可重现
python3 configurable_generator.py --types tree complex --count 5 --seed 42 --output reproducible_test
```

### 场景4：渐进式规模测试

```bash
# 小规模
python3 configurable_generator.py --scale small --count 3 --output small_scale

# 中规模
python3 configurable_generator.py --scale medium --count 3 --output medium_scale

# 大规模
python3 configurable_generator.py --scale large --count 3 --output large_scale
```

## 📊 输出文件结构

每次生成都会创建包含以下文件的目录：

```
workflows_medium_20251005_123456/
├── dependency_matrix_fan_out_01_15t4p.txt      # 依赖矩阵
├── performance_matrix_fan_out_01_15t4p.txt     # 性能矩阵
├── cluster_config_fan_out_01_15t4p.json        # 集群配置
├── metadata_fan_out_01_15t4p.json              # 元数据
├── fan_out_01_15t4p_visualization.png          # 可视化图
├── ... (其他工作流文件)
└── generation_report_20251005_123456.txt       # 生成报告
```

## 🔧 高级用法

### 自定义配置文件

可以通过修改 `workflow_templates` 来自定义规模模板：

```python
custom_config = {
    'tasks_range': (15, 25),
    'processors_range': (5, 10),
    'comm_base_range': (40, 80),
    'computation_range': (5.0, 100.0),
    'processor_compute_range': (50.0, 500.0)
}

generator.generate_workflows(
    workflow_types=['tree', 'diamond'],
    count_per_type=3,
    custom_config=custom_config
)
```

### 批处理脚本

创建批处理脚本进行多轮实验：

```bash
#!/bin/bash
# 多规模批量测试

for scale in small medium large; do
    echo "生成 $scale 规模数据..."
    python3 configurable_generator.py --scale $scale --count 2 --output "batch_${scale}"
done
```

## 📈 与原版对比

| 功能 | 原版 generate_samples.py | 新版 configurable_generator.py |
|------|---------------------------|--------------------------------|
| 工作流数量 | 固定10个 | 可配置 (1-任意数量) |
| 工作流类型 | 固定10种预设 | 可选择任意组合 |
| 规模控制 | 手动编码 | 3种模板+自定义 |
| 预设配置 | 无 | 4种预设 |
| 交互模式 | 无 | 完整交互界面 |
| 命令行参数 | 无 | 完整参数支持 |
| 可重现性 | 固定种子 | 可指定种子 |

## 🎯 最佳实践

### 1. 实验设计建议

```bash
# 开发阶段：使用快速测试
python3 configurable_generator.py --preset quick_test

# 初步验证：使用综合测试
python3 configurable_generator.py --preset comprehensive

# 论文实验：使用研究论文预设
python3 configurable_generator.py --preset research_paper

# 特定分析：自定义配置
python3 configurable_generator.py --types tree diamond --count 10 --scale large
```

### 2. 目录管理

```bash
# 按日期组织实验
mkdir experiments_$(date +%Y%m%d)
cd experiments_$(date +%Y%m%d)

# 生成数据
python3 ../configurable_generator.py --preset comprehensive --output comprehensive_test

# 清理旧数据
python3 ../cleanup.py workflows
```

### 3. 结合清理工具

```bash
# 实验前清理
python3 cleanup.py workflows

# 生成新数据
python3 configurable_generator.py --preset research_paper

# 实验后清理临时文件
python3 cleanup.py temp
```

---

**🎉 现在您可以精确控制DAG生成的类型、数量和规模，让实验更加高效和有针对性！**
