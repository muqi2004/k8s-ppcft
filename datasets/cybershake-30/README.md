# CyberShake-30 工作流数据集

## 数据集描述
**CyberShake-30** 是基于南加州地震中心(SCEC) CyberShake项目的地震危险性分析工作流数据集。

## 工作流特点
- **任务数量**: 30个任务
- **工作流类型**: 地震危险性分析
- **计算特性**: 数据密集型，大量并行计算
- **依赖关系**: 多阶段流水线处理
- **应用领域**: 地震学、风险评估、灾害预测

## 数据集来源
- **原始项目**: SCEC CyberShake (http://scec.usc.edu/scecpedia/CyberShake)
- **学术引用**: Graves, R., et al. (2011). "CyberShake: A physics-based seismic hazard model for southern California." Pure and Applied Geophysics, 168(3-4), 367-381.
- **工作流描述**: 用于计算特定地点的地震危险性曲线，包括地震波传播模拟、强地面运动计算等

## 工作流结构
```
Task 0 (数据预处理)
├── Task 1-5 (地震源建模)
│   ├── Task 6-10 (波传播计算)
│   │   ├── Task 11-14 (频域分析)
│   │   │   ├── Task 15-18 (时域转换)
│   │   │   │   ├── Task 19-21 (强度度量计算)
│   │   │   │   │   ├── Task 22-24 (统计分析)
│   │   │   │   │   │   ├── Task 25 (数据聚合)
│   │   │   │   │   │   │   ├── Task 26-27 (后处理)
│   │   │   │   │   │   │   │   ├── Task 28 (结果验证)
│   │   │   │   │   │   │   │   │   └── Task 29 (报告生成)
```

## 文件说明
- `dependency_matrix.txt`: 30×30任务依赖矩阵，值表示通信数据量(MB)
- `performance_matrix.txt`: 任务在5个节点上的性能参数
- `cluster_config.json`: 5节点HPC集群配置
- `README.md`: 本说明文件

## 集群配置
- **hpc-node-1**: 高性能计算节点1 (3.0x算力, 4GB内存)
- **hpc-node-2**: 高性能计算节点2 (2.8x算力, 3GB内存)
- **memory-intensive**: 大内存节点 (2.2x算力, 8GB内存)
- **compute-node**: 标准计算节点 (2.5x算力, 2GB内存)
- **fast-compute**: 快速计算节点 (3.5x算力, 1.5GB内存)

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
- **HEFT算法**: ~800-1200秒
- **PEFT算法**: ~800-1200秒  
- **PPCFT算法**: 性能因具体实现而异

## 学术引用
如果在研究中使用此数据集，请引用：
```
Graves, R., Jordan, T. H., Callaghan, S., Deelman, E., Field, E., Juve, G., ... & Vahi, K. (2011). 
CyberShake: A physics-based seismic hazard model for southern California. 
Pure and Applied Geophysics, 168(3-4), 367-381.
```
