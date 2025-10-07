"""
经典云计算工作流DAG生成器
支持多种经典工作流模式的随机生成
"""

import random
import numpy as np
import json
import os
from typing import List, Tuple, Dict, Any
from enum import Enum
import networkx as nx
import matplotlib.pyplot as plt

class WorkflowType(Enum):
    """工作流类型枚举"""
    FAN_OUT = "fan_out"           # 扇出型：一个任务分发到多个并行任务
    FAN_IN = "fan_in"             # 扇入型：多个任务汇聚到一个任务
    PIPELINE = "pipeline"         # 流水线型：线性依赖链
    DIAMOND = "diamond"           # 钻石型：分支后汇聚
    TREE = "tree"                 # 树型：层次化分支结构
    LAYERED = "layered"           # 分层型：多层并行处理
    COMPLEX = "complex"           # 复杂型：混合多种模式
    MONTAGE = "montage"           # 天文图像处理工作流
    CYBERSHAKE = "cybershake"     # 地震模拟工作流
    EPIGENOMICS = "epigenomics"   # 基因组学工作流

class DAGGenerator:
    """DAG生成器主类"""
    
    def __init__(self, seed: int = None):
        """初始化生成器"""
        if seed is not None:
            random.seed(seed)
            np.random.seed(seed)
        
        self.task_counter = 0
        
    def generate_workflow(self, 
                         workflow_type: WorkflowType,
                         num_tasks: int,
                         num_processors: int,
                         **kwargs) -> Dict[str, Any]:
        """
        生成指定类型的工作流
        
        Args:
            workflow_type: 工作流类型
            num_tasks: 任务数量
            num_processors: 处理器数量
            **kwargs: 其他参数
            
        Returns:
            包含依赖矩阵、性能矩阵和集群配置的字典
        """
        self.task_counter = 0
        
        if workflow_type == WorkflowType.FAN_OUT:
            return self._generate_fan_out(num_tasks, num_processors, **kwargs)
        elif workflow_type == WorkflowType.FAN_IN:
            return self._generate_fan_in(num_tasks, num_processors, **kwargs)
        elif workflow_type == WorkflowType.PIPELINE:
            return self._generate_pipeline(num_tasks, num_processors, **kwargs)
        elif workflow_type == WorkflowType.DIAMOND:
            return self._generate_diamond(num_tasks, num_processors, **kwargs)
        elif workflow_type == WorkflowType.TREE:
            return self._generate_tree(num_tasks, num_processors, **kwargs)
        elif workflow_type == WorkflowType.LAYERED:
            return self._generate_layered(num_tasks, num_processors, **kwargs)
        elif workflow_type == WorkflowType.COMPLEX:
            return self._generate_complex(num_tasks, num_processors, **kwargs)
        elif workflow_type == WorkflowType.MONTAGE:
            return self._generate_montage(num_tasks, num_processors, **kwargs)
        elif workflow_type == WorkflowType.CYBERSHAKE:
            return self._generate_cybershake(num_tasks, num_processors, **kwargs)
        elif workflow_type == WorkflowType.EPIGENOMICS:
            return self._generate_epigenomics(num_tasks, num_processors, **kwargs)
        else:
            raise ValueError(f"不支持的工作流类型: {workflow_type}")
    
    def _generate_fan_out(self, num_tasks: int, num_processors: int, **kwargs) -> Dict[str, Any]:
        """生成扇出型工作流"""
        if num_tasks < 3:
            raise ValueError("扇出型工作流至少需要3个任务")
        
        # 创建依赖矩阵
        dependency_matrix = np.zeros((num_tasks, num_tasks), dtype=int)
        
        # 第一个任务扇出到中间的并行任务
        parallel_tasks = num_tasks - 2  # 除了入口和出口任务
        comm_base = kwargs.get('comm_base', 20)
        
        for i in range(1, parallel_tasks + 1):
            dependency_matrix[0][i] = comm_base + random.randint(-5, 5)
        
        # 并行任务汇聚到最后一个任务
        for i in range(1, parallel_tasks + 1):
            dependency_matrix[i][num_tasks - 1] = comm_base + random.randint(-10, 10)
        
        return self._create_workflow_data(dependency_matrix, num_processors, "fan_out", **kwargs)
    
    def _generate_fan_in(self, num_tasks: int, num_processors: int, **kwargs) -> Dict[str, Any]:
        """生成扇入型工作流"""
        if num_tasks < 3:
            raise ValueError("扇入型工作流至少需要3个任务")
        
        dependency_matrix = np.zeros((num_tasks, num_tasks), dtype=int)
        
        # 多个初始任务
        initial_tasks = num_tasks - 1
        comm_base = kwargs.get('comm_base', 15)
        
        # 所有初始任务汇聚到最后一个任务
        for i in range(initial_tasks):
            dependency_matrix[i][num_tasks - 1] = comm_base + random.randint(-5, 8)
        
        return self._create_workflow_data(dependency_matrix, num_processors, "fan_in", **kwargs)
    
    def _generate_pipeline(self, num_tasks: int, num_processors: int, **kwargs) -> Dict[str, Any]:
        """生成流水线型工作流"""
        dependency_matrix = np.zeros((num_tasks, num_tasks), dtype=int)
        
        comm_base = kwargs.get('comm_base', 25)
        
        # 创建线性依赖链
        for i in range(num_tasks - 1):
            dependency_matrix[i][i + 1] = comm_base + random.randint(-8, 12)
        
        return self._create_workflow_data(dependency_matrix, num_processors, "pipeline", **kwargs)
    
    def _generate_diamond(self, num_tasks: int, num_processors: int, **kwargs) -> Dict[str, Any]:
        """生成钻石型工作流"""
        if num_tasks < 4:
            raise ValueError("钻石型工作流至少需要4个任务")
        
        dependency_matrix = np.zeros((num_tasks, num_tasks), dtype=int)
        
        comm_base = kwargs.get('comm_base', 18)
        
        # 入口任务到中间并行任务
        middle_start = 1
        middle_end = num_tasks - 1
        
        for i in range(middle_start, middle_end):
            dependency_matrix[0][i] = comm_base + random.randint(-5, 5)
        
        # 中间任务到出口任务
        for i in range(middle_start, middle_end):
            dependency_matrix[i][num_tasks - 1] = comm_base + random.randint(-8, 8)
        
        return self._create_workflow_data(dependency_matrix, num_processors, "diamond", **kwargs)
    
    def _generate_tree(self, num_tasks: int, num_processors: int, **kwargs) -> Dict[str, Any]:
        """生成树型工作流"""
        dependency_matrix = np.zeros((num_tasks, num_tasks), dtype=int)
        
        comm_base = kwargs.get('comm_base', 22)
        branch_factor = kwargs.get('branch_factor', 2)  # 分支因子
        
        # 使用BFS构建树结构
        queue = [0]  # 从根节点开始
        current_task = 1
        
        while queue and current_task < num_tasks:
            parent = queue.pop(0)
            
            # 为当前父节点创建子节点
            children_count = min(branch_factor, num_tasks - current_task)
            for _ in range(children_count):
                if current_task < num_tasks:
                    dependency_matrix[parent][current_task] = comm_base + random.randint(-6, 6)
                    queue.append(current_task)
                    current_task += 1
        
        return self._create_workflow_data(dependency_matrix, num_processors, "tree", **kwargs)
    
    def _generate_layered(self, num_tasks: int, num_processors: int, **kwargs) -> Dict[str, Any]:
        """生成分层型工作流"""
        dependency_matrix = np.zeros((num_tasks, num_tasks), dtype=int)
        
        comm_base = kwargs.get('comm_base', 20)
        num_layers = kwargs.get('num_layers', 3)
        
        # 将任务分配到不同层
        tasks_per_layer = num_tasks // num_layers
        remainder = num_tasks % num_layers
        
        layer_sizes = [tasks_per_layer] * num_layers
        for i in range(remainder):
            layer_sizes[i] += 1
        
        # 构建层间依赖
        current_task = 0
        for layer in range(num_layers - 1):
            layer_start = current_task
            layer_end = current_task + layer_sizes[layer]
            next_layer_start = layer_end
            next_layer_end = next_layer_start + layer_sizes[layer + 1]
            
            # 当前层的每个任务连接到下一层的任务
            for i in range(layer_start, layer_end):
                for j in range(next_layer_start, min(next_layer_end, num_tasks)):
                    if random.random() < 0.6:  # 60%的概率创建连接
                        dependency_matrix[i][j] = comm_base + random.randint(-8, 8)
            
            current_task = layer_end
        
        return self._create_workflow_data(dependency_matrix, num_processors, "layered", **kwargs)
    
    def _generate_complex(self, num_tasks: int, num_processors: int, **kwargs) -> Dict[str, Any]:
        """生成复杂型工作流（混合多种模式）"""
        dependency_matrix = np.zeros((num_tasks, num_tasks), dtype=int)
        
        comm_base = kwargs.get('comm_base', 25)
        
        # 随机选择几种模式进行混合
        modes = random.sample([
            self._add_fan_out_pattern,
            self._add_pipeline_pattern,
            self._add_diamond_pattern
        ], k=random.randint(2, 3))
        
        # 应用选择的模式
        for mode in modes:
            mode(dependency_matrix, num_tasks, comm_base)
        
        return self._create_workflow_data(dependency_matrix, num_processors, "complex", **kwargs)
    
    def _generate_montage(self, num_tasks: int, num_processors: int, **kwargs) -> Dict[str, Any]:
        """生成Montage天文图像处理工作流"""
        dependency_matrix = np.zeros((num_tasks, num_tasks), dtype=int)
        
        comm_base = kwargs.get('comm_base', 30)
        
        # Montage典型结构：预处理 -> 重投影 -> 背景校正 -> 拼接
        if num_tasks >= 8:
            # 预处理阶段
            preprocess_tasks = num_tasks // 4
            # 重投影阶段
            reproject_start = preprocess_tasks
            reproject_tasks = num_tasks // 3
            # 背景校正
            background_start = reproject_start + reproject_tasks
            background_tasks = num_tasks // 4
            # 拼接
            mosaic_start = background_start + background_tasks
            
            # 构建依赖关系
            for i in range(preprocess_tasks):
                for j in range(reproject_start, min(reproject_start + reproject_tasks, num_tasks)):
                    if random.random() < 0.7:
                        dependency_matrix[i][j] = comm_base + random.randint(10, 50)
            
            for i in range(reproject_start, min(background_start, num_tasks)):
                for j in range(background_start, min(mosaic_start, num_tasks)):
                    if random.random() < 0.8:
                        dependency_matrix[i][j] = comm_base + random.randint(20, 60)
            
            for i in range(background_start, min(mosaic_start, num_tasks)):
                for j in range(mosaic_start, num_tasks):
                    dependency_matrix[i][j] = comm_base + random.randint(40, 100)
        
        return self._create_workflow_data(dependency_matrix, num_processors, "montage", **kwargs)
    
    def _generate_cybershake(self, num_tasks: int, num_processors: int, **kwargs) -> Dict[str, Any]:
        """生成CyberShake地震模拟工作流"""
        dependency_matrix = np.zeros((num_tasks, num_tasks), dtype=int)
        
        comm_base = kwargs.get('comm_base', 40)
        
        # CyberShake结构：站点准备 -> 地震波形计算 -> 后处理
        preparation_tasks = max(1, num_tasks // 5)
        computation_tasks = num_tasks - preparation_tasks - max(1, num_tasks // 5)
        postprocess_start = preparation_tasks + computation_tasks
        
        # 准备阶段到计算阶段
        for i in range(preparation_tasks):
            for j in range(preparation_tasks, postprocess_start):
                if random.random() < 0.5:
                    dependency_matrix[i][j] = comm_base + random.randint(20, 80)
        
        # 计算阶段到后处理
        for i in range(preparation_tasks, postprocess_start):
            for j in range(postprocess_start, num_tasks):
                if random.random() < 0.6:
                    dependency_matrix[i][j] = comm_base + random.randint(50, 150)
        
        return self._create_workflow_data(dependency_matrix, num_processors, "cybershake", **kwargs)
    
    def _generate_epigenomics(self, num_tasks: int, num_processors: int, **kwargs) -> Dict[str, Any]:
        """生成Epigenomics基因组学工作流"""
        dependency_matrix = np.zeros((num_tasks, num_tasks), dtype=int)
        
        comm_base = kwargs.get('comm_base', 35)
        
        # 基因组学流程：数据预处理 -> 序列比对 -> 变异检测 -> 注释
        stages = 4
        tasks_per_stage = num_tasks // stages
        
        for stage in range(stages - 1):
            stage_start = stage * tasks_per_stage
            stage_end = (stage + 1) * tasks_per_stage
            next_stage_start = stage_end
            next_stage_end = min((stage + 2) * tasks_per_stage, num_tasks)
            
            for i in range(stage_start, stage_end):
                for j in range(next_stage_start, next_stage_end):
                    if random.random() < 0.7:
                        dependency_matrix[i][j] = comm_base + random.randint(15, 70)
        
        return self._create_workflow_data(dependency_matrix, num_processors, "epigenomics", **kwargs)
    
    def _add_fan_out_pattern(self, matrix: np.ndarray, num_tasks: int, comm_base: int):
        """在现有矩阵中添加扇出模式"""
        center = random.randint(0, num_tasks - 3)
        targets = random.sample(range(center + 1, num_tasks), 
                               min(3, num_tasks - center - 1))
        for target in targets:
            if matrix[center][target] == 0:
                matrix[center][target] = comm_base + random.randint(-5, 10)
    
    def _add_pipeline_pattern(self, matrix: np.ndarray, num_tasks: int, comm_base: int):
        """在现有矩阵中添加流水线模式"""
        start = random.randint(0, num_tasks - 3)
        length = min(3, num_tasks - start)
        for i in range(start, start + length - 1):
            if matrix[i][i + 1] == 0:
                matrix[i][i + 1] = comm_base + random.randint(-3, 8)
    
    def _add_diamond_pattern(self, matrix: np.ndarray, num_tasks: int, comm_base: int):
        """在现有矩阵中添加钻石模式"""
        if num_tasks < 4:
            return
        start = random.randint(0, num_tasks - 4)
        end = start + 3
        middle = start + 1
        
        if matrix[start][middle] == 0:
            matrix[start][middle] = comm_base + random.randint(-3, 5)
        if matrix[start][middle + 1] == 0:
            matrix[start][middle + 1] = comm_base + random.randint(-3, 5)
        if matrix[middle][end] == 0:
            matrix[middle][end] = comm_base + random.randint(-3, 5)
        if matrix[middle + 1][end] == 0:
            matrix[middle + 1][end] = comm_base + random.randint(-3, 5)
    
    def _create_workflow_data(self, dependency_matrix: np.ndarray, num_processors: int, 
                             workflow_name: str, **kwargs) -> Dict[str, Any]:
        """创建完整的工作流数据"""
        num_tasks = dependency_matrix.shape[0]
        
        # 生成性能矩阵
        performance_matrix = self._generate_performance_matrix(num_tasks, **kwargs)
        
        # 生成集群配置
        cluster_config = self._generate_cluster_config(num_processors, **kwargs)
        
        return {
            'dependency_matrix': dependency_matrix,
            'performance_matrix': performance_matrix,
            'cluster_config': cluster_config,
            'metadata': {
                'workflow_type': workflow_name,
                'num_tasks': num_tasks,
                'num_processors': num_processors,
                'generation_params': kwargs
            }
        }
    
    def _generate_performance_matrix(self, num_tasks: int, **kwargs) -> List[List]:
        """生成性能矩阵"""
        comp_range = kwargs.get('computation_range', (1.0, 50.0))
        cpu_range = kwargs.get('cpu_range', (200, 400))
        mem_range = kwargs.get('memory_range', (400, 800))
        gpu_range = kwargs.get('gpu_range', (200, 400))
        
        performance_matrix = []
        performance_matrix.append([str(num_tasks)])  # 第一行是任务数
        
        for i in range(num_tasks):
            computation = round(random.uniform(*comp_range), 1)
            cpu = random.randint(*cpu_range)
            memory = random.randint(*mem_range)
            gpu = random.randint(*gpu_range)
            
            performance_matrix.append([
                str(i), str(computation), str(cpu), str(memory), str(gpu), "ubuntu:20.04"
            ])
        
        return performance_matrix
    
    def _generate_cluster_config(self, num_processors: int, **kwargs) -> Dict[str, Any]:
        """生成集群配置"""
        compute_range = kwargs.get('processor_compute_range', (20.0, 200.0))
        cpu_cap_range = kwargs.get('processor_cpu_range', (300, 800))
        mem_cap_range = kwargs.get('processor_memory_range', (600, 1500))
        gpu_cap_range = kwargs.get('processor_gpu_range', (300, 800))
        latency_range = kwargs.get('network_latency_range', (0.05, 2.0))
        bandwidth_range = kwargs.get('network_bandwidth_range', (20000.0, 200000.0))
        
        nodes = []
        for i in range(num_processors):
            node = {
                "nodeId": f"generated-node-{i}",
                "computePower": round(random.uniform(*compute_range), 1),
                "cpuCapacity": random.randint(*cpu_cap_range),
                "memoryCapacity": random.randint(*mem_cap_range),
                "gpuCapacity": random.randint(*gpu_cap_range),
                "networkLatency": round(random.uniform(*latency_range), 3),
                "networkBandwidth": round(random.uniform(*bandwidth_range), 1),
                "description": f"Generated processor {i}"
            }
            nodes.append(node)
        
        # 生成网络延迟矩阵
        network_matrix = []
        for i in range(num_processors):
            row = []
            for j in range(num_processors):
                if i == j:
                    row.append(0)
                else:
                    latency = round(random.uniform(0.01, 1.0), 3)
                    row.append(latency)
            network_matrix.append(row)
        
        return {
            "nodes": nodes,
            "networkMatrix": {
                "description": f"Generated network matrix for {num_processors} processors",
                "matrix": network_matrix
            }
        }
    
    def save_workflow(self, workflow_data: Dict[str, Any], output_dir: str, 
                     filename_prefix: str = "generated"):
        """保存工作流数据到文件"""
        os.makedirs(output_dir, exist_ok=True)
        
        # 保存依赖矩阵
        dep_matrix = workflow_data['dependency_matrix']
        dep_file = os.path.join(output_dir, f"dependency_matrix_{filename_prefix}.txt")
        with open(dep_file, 'w') as f:
            f.write(f"{dep_matrix.shape[0]}\n")
            for row in dep_matrix:
                f.write(" ".join(map(str, row)) + "\n")
        
        # 保存性能矩阵
        perf_matrix = workflow_data['performance_matrix']
        perf_file = os.path.join(output_dir, f"performance_matrix_{filename_prefix}.txt")
        with open(perf_file, 'w') as f:
            for row in perf_matrix:
                f.write(" ".join(row) + "\n")
        
        # 保存集群配置
        cluster_config = workflow_data['cluster_config']
        cluster_file = os.path.join(output_dir, f"cluster_config_{filename_prefix}.json")
        with open(cluster_file, 'w', encoding='utf-8') as f:
            json.dump(cluster_config, f, indent=2, ensure_ascii=False)
        
        # 保存元数据
        metadata_file = os.path.join(output_dir, f"metadata_{filename_prefix}.json")
        with open(metadata_file, 'w', encoding='utf-8') as f:
            # 转换numpy数组为列表以便JSON序列化
            metadata = workflow_data['metadata'].copy()
            json.dump(metadata, f, indent=2, ensure_ascii=False)
        
        return {
            'dependency_file': dep_file,
            'performance_file': perf_file,
            'cluster_file': cluster_file,
            'metadata_file': metadata_file
        }
    
    def visualize_dag(self, dependency_matrix: np.ndarray, save_path: str = None):
        """可视化DAG结构"""
        G = nx.DiGraph()
        
        # 添加节点
        num_tasks = dependency_matrix.shape[0]
        for i in range(num_tasks):
            G.add_node(i, label=f"T{i}")
        
        # 添加边
        for i in range(num_tasks):
            for j in range(num_tasks):
                if dependency_matrix[i][j] > 0:
                    G.add_edge(i, j, weight=dependency_matrix[i][j])
        
        # 绘制图形
        plt.figure(figsize=(12, 8))
        pos = nx.spring_layout(G, k=2, iterations=50)
        
        # 绘制节点
        nx.draw_networkx_nodes(G, pos, node_color='lightblue', 
                              node_size=800, alpha=0.9)
        
        # 绘制边
        nx.draw_networkx_edges(G, pos, edge_color='gray', 
                              arrows=True, arrowsize=20, alpha=0.6)
        
        # 绘制标签
        nx.draw_networkx_labels(G, pos, font_size=12, font_weight='bold')
        
        # 绘制边权重
        edge_labels = nx.get_edge_attributes(G, 'weight')
        nx.draw_networkx_edge_labels(G, pos, edge_labels, font_size=8)
        
        plt.title("Generated DAG Structure", fontsize=16, fontweight='bold')
        plt.axis('off')
        
        if save_path:
            plt.savefig(save_path, dpi=300, bbox_inches='tight')
        else:
            plt.show()
        
        plt.close()

if __name__ == "__main__":
    # 示例用法
    generator = DAGGenerator(seed=42)
    
    # 生成不同类型的工作流
    workflows = [
        (WorkflowType.FAN_OUT, 10, 3, "fan_out_example"),
        (WorkflowType.TREE, 15, 4, "tree_example"),
        (WorkflowType.MONTAGE, 20, 5, "montage_example"),
    ]
    
    for workflow_type, num_tasks, num_processors, name in workflows:
        print(f"生成 {workflow_type.value} 工作流...")
        
        workflow_data = generator.generate_workflow(
            workflow_type=workflow_type,
            num_tasks=num_tasks,
            num_processors=num_processors,
            comm_base=25,
            computation_range=(2.0, 30.0)
        )
        
        # 保存工作流
        files = generator.save_workflow(workflow_data, "generated_workflows", name)
        print(f"已保存到: {files}")
        
        # 可视化DAG
        generator.visualize_dag(
            workflow_data['dependency_matrix'], 
            f"generated_workflows/{name}_dag.png"
        )
        
        print(f"✓ {name} 生成完成\n")
