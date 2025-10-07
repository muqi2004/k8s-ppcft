#!/usr/bin/env python3
"""
可配置的DAG工作流批量生成器
支持自定义任务类型、数量和规模
"""

from dag_generator import DAGGenerator, WorkflowType
import os
import json
import argparse
from datetime import datetime
from typing import List, Dict, Any

class ConfigurableWorkflowGenerator:
    """可配置的工作流生成器"""
    
    def __init__(self, seed: int = None):
        """初始化生成器"""
        self.generator = DAGGenerator(seed=seed)
        
        # 预定义的工作流模板
        self.workflow_templates = {
            'small': {
                'tasks_range': (5, 10),
                'processors_range': (2, 4),
                'comm_base_range': (10, 30)
            },
            'medium': {
                'tasks_range': (10, 20),
                'processors_range': (3, 6),
                'comm_base_range': (20, 50)
            },
            'large': {
                'tasks_range': (20, 40),
                'processors_range': (4, 8),
                'comm_base_range': (30, 80)
            },
            'custom': {
                'tasks_range': (5, 50),
                'processors_range': (2, 10),
                'comm_base_range': (10, 100)
            }
        }
    
    def generate_workflows(self, 
                          workflow_types: List[str] = None,
                          count_per_type: int = 1,
                          scale: str = 'medium',
                          custom_config: Dict[str, Any] = None,
                          output_dir: str = None) -> Dict[str, Any]:
        """
        生成工作流
        
        Args:
            workflow_types: 要生成的工作流类型列表
            count_per_type: 每种类型生成的数量
            scale: 规模模板 ('small', 'medium', 'large', 'custom')
            custom_config: 自定义配置
            output_dir: 输出目录
            
        Returns:
            生成结果字典
        """
        
        # 默认工作流类型
        if workflow_types is None:
            workflow_types = ['fan_out', 'pipeline', 'diamond', 'tree']
        
        # 创建输出目录
        if output_dir is None:
            timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
            output_dir = f"workflows_{scale}_{timestamp}"
        os.makedirs(output_dir, exist_ok=True)
        
        # 获取配置模板
        if custom_config:
            config_template = custom_config
        else:
            config_template = self.workflow_templates.get(scale, self.workflow_templates['medium'])
        
        print(f"🚀 批量生成可配置工作流")
        print("=" * 60)
        print(f"📊 配置信息:")
        print(f"   工作流类型: {', '.join(workflow_types)}")
        print(f"   每种类型数量: {count_per_type}")
        print(f"   规模模板: {scale}")
        print(f"   任务数范围: {config_template['tasks_range']}")
        print(f"   处理器数范围: {config_template['processors_range']}")
        print(f"   输出目录: {output_dir}")
        print("")
        
        # 生成工作流配置
        workflow_configs = self._create_workflow_configs(
            workflow_types, count_per_type, config_template
        )
        
        # 生成所有工作流
        generated_workflows = []
        total_count = len(workflow_configs)
        
        for i, config in enumerate(workflow_configs, 1):
            print(f"📝 [{i:2d}/{total_count}] 生成 {config['name']} ({config['type'].value})...")
            print(f"    参数: {config['tasks']}任务/{config['processors']}处理器")
            
            try:
                # 生成工作流
                workflow_data = self.generator.generate_workflow(
                    workflow_type=config['type'],
                    num_tasks=config['tasks'],
                    num_processors=config['processors'],
                    **config['params']
                )
                
                # 保存工作流
                files = self.generator.save_workflow(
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
                
                print(f"    ✅ 成功")
                
            except Exception as e:
                print(f"    ❌ 失败 - {str(e)}")
                generated_workflows.append({
                    'name': config['name'],
                    'type': config['type'].value,
                    'tasks': config['tasks'],
                    'processors': config['processors'],
                    'error': str(e),
                    'success': False
                })
        
        # 生成汇总报告
        self._create_generation_report(output_dir, generated_workflows, scale, config_template)
        
        success_count = sum(1 for w in generated_workflows if w['success'])
        print(f"\n✅ 批量生成完成！")
        print(f"📁 输出目录: {output_dir}")
        print(f"📊 成功生成: {success_count}/{total_count} 个工作流")
        
        return {
            'output_dir': output_dir,
            'workflows': generated_workflows,
            'success_count': success_count,
            'total_count': total_count
        }
    
    def _create_workflow_configs(self, workflow_types: List[str], 
                                count_per_type: int, 
                                config_template: Dict[str, Any]) -> List[Dict[str, Any]]:
        """创建工作流配置"""
        
        # 工作流类型映射
        type_mapping = {
            'fan_out': WorkflowType.FAN_OUT,
            'fan_in': WorkflowType.FAN_IN,
            'pipeline': WorkflowType.PIPELINE,
            'diamond': WorkflowType.DIAMOND,
            'tree': WorkflowType.TREE,
            'layered': WorkflowType.LAYERED,
            'complex': WorkflowType.COMPLEX,
            'montage': WorkflowType.MONTAGE,
            'cybershake': WorkflowType.CYBERSHAKE,
            'epigenomics': WorkflowType.EPIGENOMICS
        }
        
        configs = []
        
        for workflow_type in workflow_types:
            if workflow_type not in type_mapping:
                print(f"⚠️ 未知工作流类型: {workflow_type}")
                continue
            
            for i in range(count_per_type):
                # 生成随机参数
                import random
                
                tasks = random.randint(*config_template['tasks_range'])
                processors = random.randint(*config_template['processors_range'])
                comm_base = random.randint(*config_template['comm_base_range'])
                
                # 创建配置
                config = {
                    'name': f"{workflow_type}_{i+1:02d}_{tasks}t{processors}p",
                    'type': type_mapping[workflow_type],
                    'tasks': tasks,
                    'processors': processors,
                    'params': {
                        'comm_base': comm_base,
                        'computation_range': config_template.get('computation_range', (1.0, 50.0)),
                        'processor_compute_range': config_template.get('processor_compute_range', (20.0, 200.0))
                    }
                }
                
                # 添加特定类型的参数
                if workflow_type == 'tree':
                    config['params']['branch_factor'] = random.randint(2, 4)
                elif workflow_type == 'layered':
                    config['params']['num_layers'] = min(random.randint(2, 5), tasks // 3)
                
                configs.append(config)
        
        return configs
    
    def _create_generation_report(self, output_dir: str, workflows: List[Dict], 
                                 scale: str, config_template: Dict[str, Any]):
        """创建生成报告"""
        
        timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
        report_lines = []
        report_lines.append("=" * 80)
        report_lines.append("可配置工作流批量生成报告")
        report_lines.append("=" * 80)
        report_lines.append(f"生成时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
        report_lines.append(f"输出目录: {output_dir}")
        report_lines.append(f"规模模板: {scale}")
        report_lines.append(f"配置参数: {config_template}")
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
            report_lines.append("-" * 70)
            for w in successful:
                report_lines.append(f"{w['name']:30} | {w['type']:12} | {w['tasks']:2d}任务/{w['processors']}处理器")
            report_lines.append("")
        
        # 工作流类型分布
        type_counts = {}
        task_stats = {'min': float('inf'), 'max': 0, 'total': 0}
        processor_stats = {'min': float('inf'), 'max': 0, 'total': 0}
        
        for w in successful:
            wf_type = w['type']
            type_counts[wf_type] = type_counts.get(wf_type, 0) + 1
            
            task_stats['min'] = min(task_stats['min'], w['tasks'])
            task_stats['max'] = max(task_stats['max'], w['tasks'])
            task_stats['total'] += w['tasks']
            
            processor_stats['min'] = min(processor_stats['min'], w['processors'])
            processor_stats['max'] = max(processor_stats['max'], w['processors'])
            processor_stats['total'] += w['processors']
        
        if type_counts:
            report_lines.append("📈 工作流类型分布:")
            report_lines.append("-" * 30)
            for wf_type, count in sorted(type_counts.items()):
                report_lines.append(f"{wf_type:15}: {count} 个")
            report_lines.append("")
            
            report_lines.append("📊 规模统计:")
            report_lines.append("-" * 30)
            if successful:
                avg_tasks = task_stats['total'] / len(successful)
                avg_processors = processor_stats['total'] / len(successful)
                report_lines.append(f"任务数: {task_stats['min']}-{task_stats['max']} (平均 {avg_tasks:.1f})")
                report_lines.append(f"处理器数: {processor_stats['min']}-{processor_stats['max']} (平均 {avg_processors:.1f})")
            report_lines.append("")
        
        # 使用说明
        report_lines.append("📚 使用说明:")
        report_lines.append("-" * 30)
        report_lines.append("1. 确保调度器API服务运行在 http://localhost:8080")
        report_lines.append("2. 使用 scheduler_tester.py 进行批量测试:")
        report_lines.append(f"   cd {output_dir}")
        report_lines.append("   python3 ../scheduler_tester.py")
        report_lines.append("3. 或使用 BatchWorkflowTester 进行自动化测试")
        
        # 保存报告
        report_path = os.path.join(output_dir, f"generation_report_{timestamp}.txt")
        with open(report_path, 'w', encoding='utf-8') as f:
            f.write("\\n".join(report_lines))
        
        print(f"📋 生成报告已保存: {report_path}")

def create_preset_configs():
    """创建预设配置"""
    return {
        'quick_test': {
            'workflow_types': ['fan_out', 'pipeline', 'diamond'],
            'count_per_type': 1,
            'scale': 'small'
        },
        'comprehensive': {
            'workflow_types': ['fan_out', 'fan_in', 'pipeline', 'diamond', 'tree', 'layered'],
            'count_per_type': 2,
            'scale': 'medium'
        },
        'research_paper': {
            'workflow_types': ['fan_out', 'pipeline', 'diamond', 'tree', 'layered', 'montage', 'cybershake'],
            'count_per_type': 3,
            'scale': 'large'
        },
        'algorithm_comparison': {
            'workflow_types': ['tree', 'diamond', 'complex'],
            'count_per_type': 5,
            'scale': 'medium'
        }
    }

def interactive_mode():
    """交互式配置模式"""
    print("🎯 交互式工作流生成器")
    print("=" * 50)
    
    # 选择预设或自定义
    print("\\n📋 选择配置模式:")
    print("1. 快速测试 (3种类型, 各1个, 小规模)")
    print("2. 综合测试 (6种类型, 各2个, 中规模)")
    print("3. 研究论文 (7种类型, 各3个, 大规模)")
    print("4. 算法对比 (3种类型, 各5个, 中规模)")
    print("5. 自定义配置")
    
    choice = input("\\n请选择 (1-5): ").strip()
    
    presets = create_preset_configs()
    preset_names = ['quick_test', 'comprehensive', 'research_paper', 'algorithm_comparison']
    
    if choice in ['1', '2', '3', '4']:
        preset_name = preset_names[int(choice) - 1]
        config = presets[preset_name]
        print(f"\\n✅ 已选择预设: {preset_name}")
        print(f"   工作流类型: {', '.join(config['workflow_types'])}")
        print(f"   每种类型数量: {config['count_per_type']}")
        print(f"   规模: {config['scale']}")
        
        return config
    
    elif choice == '5':
        print("\\n🔧 自定义配置:")
        
        # 选择工作流类型
        available_types = ['fan_out', 'fan_in', 'pipeline', 'diamond', 'tree', 'layered', 'complex', 'montage', 'cybershake', 'epigenomics']
        print(f"\\n可用工作流类型: {', '.join(available_types)}")
        types_input = input("请输入要生成的类型 (用逗号分隔): ").strip()
        workflow_types = [t.strip() for t in types_input.split(',') if t.strip() in available_types]
        
        if not workflow_types:
            print("❌ 未选择有效的工作流类型，使用默认配置")
            workflow_types = ['fan_out', 'pipeline', 'diamond']
        
        # 每种类型的数量
        try:
            count_per_type = int(input("每种类型生成数量 (默认2): ").strip() or "2")
        except ValueError:
            count_per_type = 2
        
        # 规模选择
        print("\\n规模选择:")
        print("1. small (5-10任务, 2-4处理器)")
        print("2. medium (10-20任务, 3-6处理器)")
        print("3. large (20-40任务, 4-8处理器)")
        scale_choice = input("请选择规模 (1-3, 默认2): ").strip() or "2"
        scale_map = {'1': 'small', '2': 'medium', '3': 'large'}
        scale = scale_map.get(scale_choice, 'medium')
        
        return {
            'workflow_types': workflow_types,
            'count_per_type': count_per_type,
            'scale': scale
        }
    
    else:
        print("❌ 无效选择，使用默认配置")
        return presets['quick_test']

def main():
    """主函数"""
    parser = argparse.ArgumentParser(description='可配置的DAG工作流批量生成器')
    parser.add_argument('--types', '-t', nargs='+', 
                       choices=['fan_out', 'fan_in', 'pipeline', 'diamond', 'tree', 'layered', 'complex', 'montage', 'cybershake', 'epigenomics'],
                       help='要生成的工作流类型')
    parser.add_argument('--count', '-c', type=int, default=1,
                       help='每种类型生成的数量 (默认: 1)')
    parser.add_argument('--scale', '-s', choices=['small', 'medium', 'large'],
                       default='medium', help='规模模板 (默认: medium)')
    parser.add_argument('--preset', '-p', choices=['quick_test', 'comprehensive', 'research_paper', 'algorithm_comparison'],
                       help='使用预设配置')
    parser.add_argument('--interactive', '-i', action='store_true',
                       help='启动交互式配置模式')
    parser.add_argument('--output', '-o', help='输出目录')
    parser.add_argument('--seed', type=int, help='随机种子')
    
    args = parser.parse_args()
    
    # 创建生成器
    generator = ConfigurableWorkflowGenerator(seed=args.seed)
    
    if args.interactive:
        # 交互模式
        config = interactive_mode()
        result = generator.generate_workflows(
            workflow_types=config['workflow_types'],
            count_per_type=config['count_per_type'],
            scale=config['scale'],
            output_dir=args.output
        )
    elif args.preset:
        # 预设模式
        presets = create_preset_configs()
        config = presets[args.preset]
        print(f"🎯 使用预设配置: {args.preset}")
        result = generator.generate_workflows(
            workflow_types=config['workflow_types'],
            count_per_type=config['count_per_type'],
            scale=config['scale'],
            output_dir=args.output
        )
    else:
        # 命令行参数模式
        workflow_types = args.types or ['fan_out', 'pipeline', 'diamond', 'tree']
        result = generator.generate_workflows(
            workflow_types=workflow_types,
            count_per_type=args.count,
            scale=args.scale,
            output_dir=args.output
        )
    
    print(f"\\n🎯 下一步:")
    print(f"1. 进入目录: cd {result['output_dir']}")
    print("2. 启动调度器API服务")
    print("3. 使用调度测试器进行批量测试")
    print("4. 查看生成的报告文件")

if __name__ == "__main__":
    main()
