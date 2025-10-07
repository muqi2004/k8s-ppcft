# 公开可用的DAG调度实验数据集

本目录包含了三个经典的科学工作流数据集，用于DAG调度算法的研究和实验。

## 📊 数据集概览

| 数据集 | 任务数 | 工作流类型 | 计算特性 | 应用领域 | 来源 |
|--------|--------|------------|----------|----------|------|
| **Montage-25** | 25 | 天文图像处理 | 计算密集型 | 天文学、图像处理 | NASA/IPAC |
| **CyberShake-30** | 30 | 地震危险性分析 | 数据密集型 | 地震学、风险评估 | SCEC |
| **Epigenomics-24** | 24 | 基因组数据分析 | 数据处理密集 | 生物信息学、基因组学 | USC |

## 🔧 数据集特点

### 1. 标准化格式
- **依赖矩阵**: `dependency_matrix.txt` - N×N矩阵，表示任务间依赖和通信数据量
- **性能矩阵**: `performance_matrix.txt` - 任务在不同节点上的执行参数
- **集群配置**: `cluster_config.json` - 异构集群的节点配置和网络拓扑

### 2. 真实工作流基础
所有数据集都基于真实的科学计算项目：
- **Montage**: NASA天文图像镶嵌项目
- **CyberShake**: 南加州地震中心地震分析项目  
- **Epigenomics**: USC基因组学数据分析项目

### 3. 多样化特性
- **不同规模**: 24-30个任务，适合不同测试需求
- **不同类型**: 计算密集型、数据密集型、数据处理密集型
- **异构集群**: 每个数据集配置不同类型的计算节点

## 📖 使用方法

### 基本使用
```python
import requests

# 选择数据集和算法
dataset_path = "datasets/montage-25/"
algorithm = "HEFT"  # 或 "PEFT", "PPCFT"

# 准备文件
data = {'algorithm': algorithm}
files = {
    'dependencyMatrix': open(f'{dataset_path}dependency_matrix.txt', 'rb'),
    'performanceMatrix': open(f'{dataset_path}performance_matrix.txt', 'rb'),
    'clusterConfig': open(f'{dataset_path}cluster_config.json', 'rb')
}

# 发送请求
response = requests.post('http://localhost:8080/api/dag/upload', 
                        files=files, data=data)

# 处理结果
if response.status_code == 200:
    result = response.json()
    makespan = result['scheduleResult']['makespan'] / 1000000000  # 转换为秒
    print(f"{algorithm} on {dataset_path}: {makespan:.2f}s")
```

### 批量测试
```python
datasets = [
    ("montage-25", "Montage天文图像处理"),
    ("cybershake-30", "CyberShake地震分析"), 
    ("epigenomics-24", "Epigenomics基因组分析")
]

algorithms = ["HEFT", "PEFT", "PPCFT"]

for dataset_name, description in datasets:
    print(f"\n🔍 测试 {description}")
    for algorithm in algorithms:
        # 测试代码...
```

## 🏆 实验建议

### 1. 算法验证
- 使用 **Montage-25** 进行快速算法验证
- 检查依赖关系满足情况
- 验证基本功能正确性

### 2. 性能对比
- 在所有三个数据集上测试不同算法
- 比较makespan、资源利用率等指标
- 分析算法在不同工作流类型上的表现

### 3. 可扩展性测试
- **小规模**: Epigenomics-24 (24任务)
- **中等规模**: Montage-25 (25任务)
- **较大规模**: CyberShake-30 (30任务)

### 4. 适应性分析
- **计算密集型**: Montage-25
- **数据密集型**: CyberShake-30
- **数据处理密集型**: Epigenomics-24

## 📚 学术引用

如果在研究中使用这些数据集，请引用相应的原始论文：

### Montage
```
Deelman, E., Singh, G., Su, M. H., Blythe, J., Gil, Y., Kesselman, C., ... & Katz, D. S. (2005). 
Pegasus: A framework for mapping complex scientific workflows onto distributed systems. 
Scientific Programming, 13(3), 219-237.
```

### CyberShake
```
Graves, R., Jordan, T. H., Callaghan, S., Deelman, E., Field, E., Juve, G., ... & Vahi, K. (2011). 
CyberShake: A physics-based seismic hazard model for southern California. 
Pure and Applied Geophysics, 168(3-4), 367-381.
```

### Epigenomics
```
Bharathi, S., Chervenak, A., Deelman, E., Mehta, G., Su, M. H., & Vahi, K. (2008). 
Characterization of scientific workflows. 
In Third Workshop on Workflows in Support of Large-Scale Science (pp. 1-10). IEEE.
```

## 🔍 数据集验证

每个数据集都经过验证，确保：
- ✅ 依赖关系正确（无循环依赖）
- ✅ 任务资源需求合理
- ✅ 集群配置可行
- ✅ 与调度系统兼容

## 📞 支持

如有问题或建议，请查看各数据集目录下的 `README.md` 文件获取详细信息。

---

**最后更新**: 2025年10月1日  
**版本**: 1.0  
**兼容性**: 支持HEFT、PEFT、PPCFT算法
