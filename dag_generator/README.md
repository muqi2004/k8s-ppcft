# 调度算法性能评估系统

这个系统提供了完整的DAG工作流生成和调度算法测试功能，支持HEFT、PEFT、PPCFT三种算法的自动化性能评估。

## 功能特性

### 🔧 DAG生成器 (`dag_generator.py`)
- **多种经典工作流模式**：
  - Fan-out（扇出型）
  - Fan-in（扇入型）
  - Pipeline（流水线型）
  - Diamond（钻石型）
  - Tree（树型）
  - Layered（分层型）
  - Complex（复杂型）
  - Montage（天文图像处理）
  - CyberShake（地震模拟）
  - Epigenomics（基因组学）

- **可配置参数**：
  - 任务数量和处理器数量
  - 通信成本范围
  - 计算成本范围
  - 网络延迟和带宽
  - 资源容量限制

### 📊 调度测试器 (`scheduler_tester.py`)
- **自动化测试**：支持批量测试多个工作流
- **多算法对比**：同时测试HEFT、PEFT、PPCFT
- **Excel导出**：详细的性能对比表格
- **统计分析**：算法胜率、平均性能、工作流类型分析

### 🚀 大规模评估器 (`comprehensive_evaluator.py`)
- **全面测试套件**：包含100+个不同配置的测试案例
- **针对性测试**：专门寻找算法优势场景
- **综合报告**：多维度性能分析和结论

## 安装依赖

```bash
pip install requests pandas numpy matplotlib networkx openpyxl
```

## 快速开始

### 1. 生成单个工作流

```python
from dag_generator import DAGGenerator, WorkflowType

generator = DAGGenerator(seed=42)

# 生成一个15任务4处理器的树型工作流
workflow_data = generator.generate_workflow(
    workflow_type=WorkflowType.TREE,
    num_tasks=15,
    num_processors=4,
    comm_base=25,
    computation_range=(2.0, 30.0)
)

# 保存到文件
files = generator.save_workflow(workflow_data, "output", "my_tree_workflow")
print(f"工作流已保存: {files}")

# 可视化DAG结构
generator.visualize_dag(workflow_data['dependency_matrix'], "my_workflow.png")
```

### 2. 测试单个工作流

```python
from scheduler_tester import SchedulingTester

tester = SchedulingTester("http://localhost:8080")

# 测试工作流的所有算法
result = tester.test_workflow(
    "dependency_matrix_my_workflow.txt",
    "performance_matrix_my_workflow.txt", 
    "cluster_config_my_workflow.json",
    "my_workflow"
)

# 导出结果到Excel
tester.export_to_excel("test_results.xlsx")
```

### 3. 批量生成和测试

```python
from scheduler_tester import BatchWorkflowTester

batch_tester = BatchWorkflowTester()

# 定义测试配置
test_configs = [
    {
        'name': 'small_fan_out',
        'workflow_type': WorkflowType.FAN_OUT,
        'num_tasks': 8,
        'num_processors': 3
    },
    {
        'name': 'medium_tree',
        'workflow_type': WorkflowType.TREE,
        'num_tasks': 15,
        'num_processors': 4
    }
]

# 运行批量测试
results = batch_tester.generate_and_test_batch(test_configs)
```

### 4. 大规模性能评估

```python
from comprehensive_evaluator import run_comprehensive_evaluation

# 运行全面的性能评估（100+个测试案例）
results = run_comprehensive_evaluation()
```

## 输出文件说明

### 工作流文件
- `dependency_matrix_*.txt`: 任务依赖关系矩阵
- `performance_matrix_*.txt`: 任务性能需求矩阵
- `cluster_config_*.json`: 集群配置文件
- `metadata_*.json`: 工作流元数据

### 测试结果
- `test_results_*.xlsx`: Excel格式的详细测试结果
  - **测试结果汇总**: 所有测试的makespan对比
  - **算法性能统计**: 各算法的胜率和统计指标
  - **工作流类型分析**: 不同工作流类型的性能模式
  - **详细测试结果**: 每个测试的完整信息

- `test_report_*.txt`: 文本格式的测试报告
- `evaluation_summary_*.txt`: 大规模评估的摘要报告

## 使用场景

### 1. 学术研究
- 调度算法性能对比
- 新算法的基准测试
- 工作流特征对调度性能的影响分析

### 2. 系统优化
- 识别算法的优势场景
- 参数敏感性分析
- 系统配置优化指导

### 3. 论文实验
- 生成大量标准化测试案例
- 自动化实验流程
- 专业的结果可视化

## 配置参数详解

### 工作流生成参数
```python
generation_params = {
    'comm_base': 25,                    # 基础通信成本
    'computation_range': (1.0, 50.0),  # 任务计算成本范围
    'processor_compute_range': (20.0, 200.0),  # 处理器计算能力范围
    'cpu_range': (200, 400),            # CPU需求范围
    'memory_range': (400, 800),         # 内存需求范围
    'gpu_range': (200, 400),            # GPU需求范围
    'network_latency_range': (0.05, 2.0),      # 网络延迟范围
    'network_bandwidth_range': (20000.0, 200000.0),  # 网络带宽范围
    'branch_factor': 2,                 # 树型工作流的分支因子
    'num_layers': 3                     # 分层工作流的层数
}
```

## 高级用法

### 自定义工作流模式
```python
# 可以继承DAGGenerator类来实现自定义工作流模式
class CustomDAGGenerator(DAGGenerator):
    def _generate_custom_pattern(self, num_tasks, num_processors, **kwargs):
        # 实现自定义的DAG生成逻辑
        pass
```

### 扩展测试指标
```python
# 可以继承SchedulingTester类来添加自定义测试指标
class ExtendedTester(SchedulingTester):
    def _calculate_custom_metrics(self, result):
        # 计算自定义性能指标
        pass
```

## 注意事项

1. **API服务**: 确保调度器API服务在`http://localhost:8080`运行
2. **文件权限**: 确保有写入输出目录的权限
3. **内存使用**: 大规模测试可能消耗较多内存
4. **网络超时**: 复杂工作流的调度可能需要较长时间

## 故障排除

### 常见问题
1. **连接错误**: 检查API服务是否正常运行
2. **文件格式错误**: 确保生成的文件格式正确
3. **内存不足**: 减少并发测试数量或增加系统内存
4. **超时错误**: 增加请求超时时间或简化工作流复杂度

### 调试建议
- 使用小规模测试验证系统功能
- 检查日志文件获取详细错误信息
- 逐步增加测试规模定位问题

## 贡献指南

欢迎提交问题报告、功能请求和代码贡献！

## 许可证

本项目采用MIT许可证。
