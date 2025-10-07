# Epigenomics-24 工作流数据集

## 数据集描述
**Epigenomics-24** 是基于南加州大学(USC) Epigenomics项目的基因组学数据分析工作流数据集。

## 工作流特点
- **任务数量**: 24个任务
- **工作流类型**: 基因组学数据分析
- **计算特性**: 数据处理密集，多阶段流水线
- **依赖关系**: 层次化数据处理流程
- **应用领域**: 生物信息学、基因组学、表观遗传学

## 数据集来源
- **原始项目**: USC Epigenomics (http://epigenome.usc.edu/)
- **学术引用**: Bharathi, S., et al. (2008). "Characterization of scientific workflows." In Third Workshop on Workflows in Support of Large-Scale Science (pp. 1-10).
- **工作流描述**: 用于分析DNA甲基化和组蛋白修饰模式，包括序列比对、峰值检测、注释等步骤

## 工作流结构
```
Task 0 (数据预处理)
├── Task 1-4 (序列质控)
│   ├── Task 5-12 (序列比对)
│   │   ├── Task 13-16 (峰值检测)
│   │   │   ├── Task 17-22 (注释分析)
│   │   │   │   └── Task 23 (结果整合)
```

## 文件说明
- `dependency_matrix.txt`: 24×24任务依赖矩阵，值表示通信数据量(MB)
- `performance_matrix.txt`: 任务在4个节点上的性能参数
- `cluster_config.json`: 4节点生物信息学集群配置
- `README.md`: 本说明文件

## 集群配置
- **bio-compute-1**: 生物信息学计算节点1 (2.4x算力, 4GB内存)
- **bio-compute-2**: 生物信息学计算节点2 (2.2x算力, 3GB内存)
- **memory-server**: 大内存服务器 (1.8x算力, 8GB内存)
- **analysis-node**: 数据分析节点 (2.8x算力, 2GB内存)

## 使用示例
```python
import requests

data = {'algorithm': 'HEFT'}
files = {
    'dependencyMatrix': open('dependency_matrix.txt', 'rb'),
    'performanceMatrix': open('performance_matrix.txt', 'rb'),
    'clusterConfig': open('cluster_config.json', 'rb')
}

response = requests.post('http://localhost:8080/api/dag/upload', 
                        files=files, data=data)
```

## 预期结果
- **HEFT算法**: ~300-500秒
- **PEFT算法**: ~300-500秒
- **PPCFT算法**: 性能因具体实现而异

## 学术引用
如果在研究中使用此数据集，请引用：
```
Bharathi, S., Chervenak, A., Deelman, E., Mehta, G., Su, M. H., & Vahi, K. (2008). 
Characterization of scientific workflows. 
In Third Workshop on Workflows in Support of Large-Scale Science (pp. 1-10). IEEE.
```
