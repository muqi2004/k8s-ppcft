# 公开可用的DAG调度实验数据集

## 1. 科学工作流数据集 (Scientific Workflow Datasets)

### 1.1 Montage 工作流
- **描述**: 天文学图像镶嵌工作流，用于创建天空区域的镶嵌图像
- **特点**: 计算密集型，具有复杂的数据依赖关系
- **任务数量**: 25-1000个任务
- **应用领域**: 天文学、图像处理

### 1.2 CyberShake 工作流  
- **描述**: 地震危险性分析工作流，用于计算地震风险
- **特点**: 数据密集型，大量并行计算
- **任务数量**: 30-800个任务
- **应用领域**: 地震学、风险评估

### 1.3 Epigenomics 工作流
- **描述**: 基因组学数据分析工作流
- **特点**: 数据处理密集，多阶段流水线
- **任务数量**: 24-100个任务
- **应用领域**: 生物信息学、基因组学

### 1.4 LIGO Inspiral 工作流
- **描述**: 引力波数据分析工作流
- **特点**: 计算密集型，实时性要求高
- **任务数量**: 50-1000个任务
- **应用领域**: 物理学、引力波探测

## 2. 数据集获取方式

### 2.1 WorkflowSim 数据集
- **网站**: https://github.com/WorkflowSim/WorkflowSim-1.0
- **格式**: DAX (XML格式)
- **包含**: 任务图、执行时间、数据传输大小

### 2.2 Pegasus 工作流库
- **网站**: https://pegasus.isi.edu/
- **格式**: DAX, YAML
- **特点**: 真实科学应用的工作流模板

### 2.3 Google 集群数据集
- **网站**: https://github.com/google/cluster-data
- **格式**: CSV
- **特点**: 真实生产环境的任务调度数据

## 3. 推荐使用的标准数据集

基于学术研究的常用程度，推荐以下数据集：

1. **小规模测试** (10-50个任务):
   - Montage_25
   - Epigenomics_24
   - CyberShake_30

2. **中等规模** (50-200个任务):
   - Montage_100
   - LIGO_100
   - CyberShake_100

3. **大规模测试** (200+个任务):
   - Montage_1000
   - CyberShake_1000
   - LIGO_1000

## 4. 数据集格式说明

标准的DAG数据集通常包含：
- **依赖矩阵**: 任务间的依赖关系
- **性能矩阵**: 任务在不同处理器上的执行时间
- **通信矩阵**: 任务间的数据传输大小
- **集群配置**: 处理器性能和网络拓扑

## 5. 使用建议

1. **算法验证**: 使用小规模数据集快速验证算法正确性
2. **性能对比**: 使用中等规模数据集进行算法性能对比
3. **可扩展性测试**: 使用大规模数据集测试算法的可扩展性
4. **多样性测试**: 使用不同类型的工作流测试算法的适应性

## 6. 引用信息

如果在学术研究中使用这些数据集，请引用相关论文：

- WorkflowSim: Chen, W., & Deelman, E. (2012). WorkflowSim: A toolkit for simulating scientific workflows in distributed environments.
- Pegasus: Deelman, E., et al. (2015). Pegasus, a workflow management system for science automation.
