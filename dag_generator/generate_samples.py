#!/usr/bin/env python3
"""
简单的批量DAG生成示例
演示如何批量生成多种类型的工作流
"""

from dag_generator import DAGGenerator, WorkflowType
import os
import json
from datetime import datetime

def generate_sample_workflows():
    """生成示例工作流集合"""
    
    print("🚀 批量生成示例工作流")
    print("=" * 60)
    
    # 创建输出目录
    timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
    output_dir = f"sample_workflows_{timestamp}"
    os.makedirs(output_dir, exist_ok=True)
    
    # 初始化生成器
    generator = DAGGenerator(seed=42)
    
    # 定义要生成的工作流配置
    workflow_configs = [
        # 小规模测试
        {
            'name': 'small_fan_out',
            'type': WorkflowType.FAN_OUT,
            'tasks': 6,
            'processors': 3,
            'params': {'comm_base': 15}
        },
        {
            'name': 'small_pipeline', 
            'type': WorkflowType.PIPELINE,
            'tasks': 8,
            'processors': 3,
            'params': {'comm_base': 20}
        },
        {
            'name': 'small_diamond',
            'type': WorkflowType.DIAMOND,
            'tasks': 7,
            'processors': 3,
            'params': {'comm_base': 18}
        },
        
        # 中等规模测试
        {
            'name': 'medium_tree',
            'type': WorkflowType.TREE,
            'tasks': 12,
            'processors': 4,
            'params': {'comm_base': 25, 'branch_factor': 2}
        },
        {
            'name': 'medium_layered',
            'type': WorkflowType.LAYERED,
            'tasks': 15,
            'processors': 4,
            'params': {'comm_base': 30, 'num_layers': 3}
        },
        
        # 真实应用场景
        {
            'name': 'montage_workflow',
            'type': WorkflowType.MONTAGE,
            'tasks': 16,
            'processors': 4,
            'params': {'comm_base': 35}
        },
        {
            'name': 'cybershake_workflow',
            'type': WorkflowType.CYBERSHAKE,
            'tasks': 18,
            'processors': 5,
            'params': {'comm_base': 40}
        },
        
        # 复杂场景
        {
            'name': 'complex_workflow',
            'type': WorkflowType.COMPLEX,
            'tasks': 20,
            'processors': 5,
            'params': {'comm_base': 45}
        }
    ]
    
    # 生成所有工作流
    generated_workflows = []
    
    for i, config in enumerate(workflow_configs, 1):
        print(f"📝 [{i:2d}/{len(workflow_configs)}] 生成 {config['name']} ({config['type'].value})...")
        
        try:
            # 生成工作流
            workflow_data = generator.generate_workflow(
                workflow_type=config['type'],
                num_tasks=config['tasks'],
                num_processors=config['processors'],
                **config['params']
            )
            
            # 保存工作流
            files = generator.save_workflow(
                workflow_data, 
                output_dir, 
                config['name']
            )
            
            # 记录生成信息
            generated_workflows.append({
                'name': config['name'],
                'type': config['type'].value,
                'tasks': config['tasks'],
                'processors': config['processors'],
                'files': files,
                'success': True
            })
            
            print(f"   ✅ 成功 - {config['tasks']}任务/{config['processors']}处理器")
            
        except Exception as e:
            print(f"   ❌ 失败 - {str(e)}")
            generated_workflows.append({
                'name': config['name'],
                'type': config['type'].value,
                'tasks': config['tasks'],
                'processors': config['processors'],
                'error': str(e),
                'success': False
            })
    
    print(f"\n✅ 批量生成完成！")
    print(f"📁 输出目录: {output_dir}")
    print(f"📊 成功生成: {sum(1 for w in generated_workflows if w['success'])}/{len(generated_workflows)} 个工作流")
    
    return output_dir, generated_workflows

if __name__ == "__main__":
    output_dir, workflows = generate_sample_workflows()
    
    print("\n🎯 下一步:")
    print(f"1. 进入目录: cd {output_dir}")
    print("2. 启动调度器API服务")
    print("3. 使用 scheduler_tester.py 进行测试")
    print("4. 查看结果文件")
