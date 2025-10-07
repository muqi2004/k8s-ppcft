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
        },
        
        # 极端场景
        {
            'name': 'extreme_comm_intensive',
            'type': WorkflowType.TREE,
            'tasks': 10,
            'processors': 3,
            'params': {
                'comm_base': 80,
                'computation_range': (1.0, 5.0),
                'processor_compute_range': (100.0, 200.0),
                'network_latency_range': (2.0, 5.0),
                'network_bandwidth_range': (8000.0, 15000.0)
            }
        },
        {
            'name': 'extreme_heterogeneous',
            'type': WorkflowType.DIAMOND,
            'tasks': 12,
            'processors': 4,
            'params': {
                'comm_base': 30,
                'computation_range': (1.0, 100.0),
                'processor_compute_range': (10.0, 500.0),
                'network_latency_range': (0.05, 5.0),
                'network_bandwidth_range': (5000.0, 300000.0)
            }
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
    
    # 生成批量测试脚本
    create_batch_test_script(output_dir, generated_workflows)
    
    # 生成汇总报告
    create_generation_report(output_dir, generated_workflows, timestamp)
    
    print(f"\n✅ 批量生成完成！")
    print(f"📁 输出目录: {output_dir}")
    print(f"📊 成功生成: {sum(1 for w in generated_workflows if w['success'])}/{len(generated_workflows)} 个工作流")
    
    return output_dir, generated_workflows

def create_batch_test_script(output_dir, workflows):
    """创建批量测试脚本"""
    
    script_content = '''#!/usr/bin/env python3
"""
自动生成的批量测试脚本
使用此脚本测试所有生成的工作流
"""

from scheduler_tester import SchedulingTester
import os
import sys

def main():
    print("🧪 开始批量测试工作流...")
    
    # 检查API服务
    tester = SchedulingTester()
    
    # 获取当前目录中的所有工作流
    workflow_groups = {}
    for filename in os.listdir('.'):
        if filename.startswith('dependency_matrix_'):
            workflow_name = filename.replace('dependency_matrix_', '').replace('.txt', '')
            if workflow_name not in workflow_groups:
                workflow_groups[workflow_name] = {}
            workflow_groups[workflow_name]['dependency'] = filename
        elif filename.startswith('performance_matrix_'):
            workflow_name = filename.replace('performance_matrix_', '').replace('.txt', '')
            if workflow_name not in workflow_groups:
                workflow_groups[workflow_name] = {}
            workflow_groups[workflow_name]['performance'] = filename
        elif filename.startswith('cluster_config_'):
            workflow_name = filename.replace('cluster_config_', '').replace('.json', '')
            if workflow_name not in workflow_groups:
                workflow_groups[workflow_name] = {}
            workflow_groups[workflow_name]['cluster'] = filename
    
    # 验证并测试工作流
    valid_workflows = []
    for name, files in workflow_groups.items():
        if all(key in files for key in ['dependency', 'performance', 'cluster']):
            valid_workflows.append((name, files))
    
    print(f"📋 找到 {len(valid_workflows)} 个完整的工作流")
    
    if not valid_workflows:
        print("❌ 没有找到完整的工作流文件")
        return
    
    # 测试所有工作流
    for i, (name, files) in enumerate(valid_workflows, 1):
        print(f"\\n🧪 [{i:2d}/{len(valid_workflows)}] 测试 {name}...")
        
        try:
            result = tester.test_workflow(
                files['dependency'],
                files['performance'],
                files['cluster'],
                name
            )
            
            print("   结果:")
            for algorithm, alg_result in result['algorithms'].items():
                if alg_result['success']:
                    print(f"     {algorithm}: {alg_result['makespan_seconds']:.6f}s")
                else:
                    print(f"     {algorithm}: 失败 - {alg_result.get('error', '未知错误')}")
                    
        except Exception as e:
            print(f"   ❌ 测试失败: {e}")
    
    # 导出结果
    print("\\n📊 导出测试结果...")
    try:
        tester.export_to_excel("batch_test_results.xlsx")
        tester.generate_test_report("batch_test_report.txt")
        print("✅ 结果已导出:")
        print("   📊 Excel: batch_test_results.xlsx")
        print("   📄 报告: batch_test_report.txt")
    except Exception as e:
        print(f"❌ 导出失败: {e}")

if __name__ == "__main__":
    main()
'''
    
    script_path = os.path.join(output_dir, "run_batch_test.py")
    with open(script_path, 'w', encoding='utf-8') as f:
        f.write(script_content)
    
    # 使脚本可执行
    os.chmod(script_path, 0o755)
    
    print(f"📜 批量测试脚本已创建: {script_path}")

def create_generation_report(output_dir, workflows, timestamp):
    """创建生成报告"""
    
    report_lines = []
    report_lines.append("=" * 80)
    report_lines.append("工作流批量生成报告")
    report_lines.append("=" * 80)
    report_lines.append(f"生成时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
    report_lines.append(f"输出目录: {output_dir}")
    report_lines.append("")
    
    # 统计信息
    successful = [w for w in workflows if w['success']]
    failed = [w for w in workflows if not w['success']]
    
    report_lines.append("📊 生成统计:")
    report_lines.append(f"   总数: {len(workflows)}")
    report_lines.append(f"   成功: {len(successful)}")
    report_lines.append(f"   失败: {len(failed)}")
    report_lines.append("")
    
    # 成功的工作流
    if successful:
        report_lines.append("✅ 成功生成的工作流:")
        report_lines.append("-" * 60)
        for w in successful:
            report_lines.append(f"{w['name']:25} | {w['type']:12} | {w['tasks']:2d}任务/{w['processors']}处理器")
        report_lines.append("")
    
    # 失败的工作流
    if failed:
        report_lines.append("❌ 生成失败的工作流:")
        report_lines.append("-" * 60)
        for w in failed:
            report_lines.append(f"{w['name']:25} | {w['type']:12} | 错误: {w['error']}")
        report_lines.append("")
    
    # 工作流类型分布
    type_counts = {}
    for w in successful:
        wf_type = w['type']
        type_counts[wf_type] = type_counts.get(wf_type, 0) + 1
    
    if type_counts:
        report_lines.append("📈 工作流类型分布:")
        report_lines.append("-" * 30)
        for wf_type, count in sorted(type_counts.items()):
            report_lines.append(f"{wf_type:15}: {count} 个")
        report_lines.append("")
    
    # 使用说明
    report_lines.append("📚 使用说明:")
    report_lines.append("-" * 30)
    report_lines.append("1. 确保调度器API服务运行在 http://localhost:8080")
    report_lines.append("2. 运行批量测试: python run_batch_test.py")
    report_lines.append("3. 查看测试结果: batch_test_results.xlsx")
    report_lines.append("4. 或者使用 scheduler_tester.py 进行自定义测试")
    
    # 保存报告
    report_path = os.path.join(output_dir, f"generation_report_{timestamp}.txt")
    with open(report_path, 'w', encoding='utf-8') as f:
        f.write("\\n".join(report_lines))
    
    print(f"📋 生成报告已保存: {report_path}")

if __name__ == "__main__":
    output_dir, workflows = generate_sample_workflows()
    
    print("\\n🎯 下一步:")
    print(f"1. 进入目录: cd {output_dir}")
    print("2. 启动调度器API服务")
    print("3. 运行批量测试: python run_batch_test.py")
    print("4. 查看结果文件")
