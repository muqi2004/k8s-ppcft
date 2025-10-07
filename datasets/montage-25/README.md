# Montage-25 工作流数据集

## 数据集描述
**Montage-25** 是基于NASA/IPAC Montage项目的天文图像镶嵌工作流数据集。

## 工作流特点
- **任务数量**: 25个任务
- **工作流类型**: 天文图像处理
- **计算特性**: 计算密集型
- **依赖关系**: 复杂的数据流依赖
- **应用领域**: 天文学、图像处理

## 数据集来源
- **原始项目**: NASA/IPAC Montage (http://montage.ipac.caltech.edu/)
- **学术引用**: Deelman, E., et al. (2003). "Mapping abstract complex workflows onto grid environments." Journal of Grid Computing, 1(1), 25-39.
- **工作流描述**: 用于创建天空区域的镶嵌图像，包括重投影、背景校正、镶嵌等步骤

## 工作流结构
```
Task 0 (入口任务)
├── Task 1-4 (图像重投影)
│   ├── Task 5-12 (背景差分)
│   │   ├── Task 13-16 (背景拟合)
│   │   │   ├── Task 17-22 (背景校正)
│   │   │   │   ├── Task 23 (图像镶嵌)
│   │   │   │   │   └── Task 24 (JPEG转换)
```

## 文件说明
- `dependency_matrix.txt`: 25×25任务依赖矩阵，值表示通信数据量(MB)
- `performance_matrix.txt`: 任务在4个节点上的性能参数
- `cluster_config.json`: 4节点异构集群配置
- `README.md`: 本说明文件

## 集群配置
- **compute-node-1**: 高性能计算节点 (2.0x算力, 2GB内存)
- **compute-node-2**: 标准计算节点 (1.8x算力, 1.5GB内存)  
- **memory-node**: 大内存节点 (1.5x算力, 4GB内存)
- **fast-node**: 快速节点 (2.5x算力, 1GB内存)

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
- **HEFT算法**: ~400-600秒
- **PEFT算法**: ~400-600秒
- **PPCFT算法**: 性能因具体实现而异

## 学术引用
如果在研究中使用此数据集，请引用：
```
Deelman, E., Singh, G., Su, M. H., Blythe, J., Gil, Y., Kesselman, C., ... & Katz, D. S. (2005). 
Pegasus: A framework for mapping complex scientific workflows onto distributed systems. 
Scientific Programming, 13(3), 219-237.
```
