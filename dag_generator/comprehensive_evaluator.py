"""
大规模调度算法性能评估系统
支持多种经典工作流模式的随机生成和自动化测试
"""

from dag_generator import DAGGenerator, WorkflowType
from scheduler_tester import SchedulingTester, BatchWorkflowTester
import random
import numpy as np
from datetime import datetime
import os

def create_comprehensive_test_suite():
    """创建全面的测试套件"""
    
    # 设置随机种子以确保可重现性
    random.seed(42)
    np.random.seed(42)
    
    test_configs = []
    
    # 1. 基础工作流类型测试（小规模）
    basic_workflows = [
        WorkflowType.FAN_OUT,
        WorkflowType.FAN_IN, 
        WorkflowType.PIPELINE,
        WorkflowType.DIAMOND,
        WorkflowType.TREE,
        WorkflowType.LAYERED
    ]
    
    for wf_type in basic_workflows:
        for tasks in [6, 10, 15]:
            for processors in [3, 4]:
                test_configs.append({
                    'name': f'{wf_type.value}_t{tasks}_p{processors}',
                    'workflow_type': wf_type,
                    'num_tasks': tasks,
                    'num_processors': processors,
                    'generation_params': {
                        'comm_base': random.randint(15, 35),
                        'computation_range': (1.0, 30.0),
                        'processor_compute_range': (20.0, 150.0)
                    }
                })
    
    # 2. 真实应用工作流测试
    real_world_workflows = [
        WorkflowType.MONTAGE,
        WorkflowType.CYBERSHAKE,
        WorkflowType.EPIGENOMICS
    ]
    
    for wf_type in real_world_workflows:
        for tasks in [12, 20, 30]:
            for processors in [4, 6]:
                test_configs.append({
                    'name': f'{wf_type.value}_t{tasks}_p{processors}',
                    'workflow_type': wf_type,
                    'num_tasks': tasks,
                    'num_processors': processors,
                    'generation_params': {
                        'comm_base': random.randint(25, 50),
                        'computation_range': (2.0, 50.0),
                        'processor_compute_range': (30.0, 200.0)
                    }
                })
    
    # 3. 复杂工作流测试（大规模）
    for tasks in [25, 40, 60]:
        for processors in [5, 8]:
            test_configs.append({
                'name': f'complex_t{tasks}_p{processors}',
                'workflow_type': WorkflowType.COMPLEX,
                'num_tasks': tasks,
                'num_processors': processors,
                'generation_params': {
                    'comm_base': random.randint(30, 60),
                    'computation_range': (1.0, 80.0),
                    'processor_compute_range': (25.0, 250.0)
                }
            })
    
    # 4. 极端场景测试
    extreme_configs = [
        # 高通信成本场景
        {
            'name': 'extreme_high_comm_t15_p3',
            'workflow_type': WorkflowType.TREE,
            'num_tasks': 15,
            'num_processors': 3,
            'generation_params': {
                'comm_base': 100,
                'computation_range': (1.0, 10.0),
                'processor_compute_range': (10.0, 50.0),
                'network_latency_range': (1.0, 5.0),
                'network_bandwidth_range': (5000.0, 20000.0)
            }
        },
        # 高计算成本场景
        {
            'name': 'extreme_high_comp_t20_p4',
            'workflow_type': WorkflowType.LAYERED,
            'num_tasks': 20,
            'num_processors': 4,
            'generation_params': {
                'comm_base': 5,
                'computation_range': (50.0, 200.0),
                'processor_compute_range': (5.0, 30.0),
                'network_latency_range': (0.01, 0.1),
                'network_bandwidth_range': (100000.0, 300000.0)
            }
        },
        # 异构性极强场景
        {
            'name': 'extreme_heterogeneous_t12_p5',
            'workflow_type': WorkflowType.DIAMOND,
            'num_tasks': 12,
            'num_processors': 5,
            'generation_params': {
                'comm_base': 30,
                'computation_range': (1.0, 100.0),
                'processor_compute_range': (5.0, 500.0),
                'network_latency_range': (0.01, 10.0),
                'network_bandwidth_range': (1000.0, 500000.0)
            }
        }
    ]
    
    test_configs.extend(extreme_configs)
    
    # 5. 参数敏感性测试
    sensitivity_base = {
        'workflow_type': WorkflowType.TREE,
        'num_tasks': 12,
        'num_processors': 3
    }
    
    # 测试不同通信成本
    for comm_base in [5, 15, 30, 60, 100]:
        test_configs.append({
            'name': f'sensitivity_comm_{comm_base}_t12_p3',
            **sensitivity_base,
            'generation_params': {
                'comm_base': comm_base,
                'computation_range': (5.0, 25.0),
                'processor_compute_range': (50.0, 100.0)
            }
        })
    
    # 测试不同处理器异构程度
    for comp_range in [(10.0, 20.0), (5.0, 50.0), (1.0, 100.0), (1.0, 500.0)]:
        test_configs.append({
            'name': f'sensitivity_hetero_{comp_range[0]}_{comp_range[1]}_t12_p3',
            **sensitivity_base,
            'generation_params': {
                'comm_base': 25,
                'computation_range': (5.0, 30.0),
                'processor_compute_range': comp_range
            }
        })
    
    return test_configs

def create_targeted_test_suite():
    """创建针对性的测试套件（寻找算法优势场景）"""
    
    test_configs = []
    
    # 基于之前发现的模式，创建可能有利于PEFT/PPCFT的场景
    
    # 1. 通信密集型场景
    comm_intensive_configs = [
        {
            'name': 'comm_intensive_fan_out_t10_p3',
            'workflow_type': WorkflowType.FAN_OUT,
            'num_tasks': 10,
            'num_processors': 3,
            'generation_params': {
                'comm_base': 80,
                'computation_range': (2.0, 8.0),
                'processor_compute_range': (150.0, 200.0),
                'network_latency_range': (2.0, 5.0),
                'network_bandwidth_range': (8000.0, 15000.0)
            }
        },
        {
            'name': 'comm_intensive_tree_t15_p4',
            'workflow_type': WorkflowType.TREE,
            'num_tasks': 15,
            'num_processors': 4,
            'generation_params': {
                'comm_base': 100,
                'computation_range': (1.0, 5.0),
                'processor_compute_range': (100.0, 300.0),
                'network_latency_range': (3.0, 8.0),
                'network_bandwidth_range': (5000.0, 12000.0)
            }
        }
    ]
    
    # 2. 极端异构场景
    heterogeneous_configs = [
        {
            'name': 'extreme_hetero_pipeline_t8_p3',
            'workflow_type': WorkflowType.PIPELINE,
            'num_tasks': 8,
            'num_processors': 3,
            'generation_params': {
                'comm_base': 50,
                'computation_range': (1.0, 80.0),
                'processor_compute_range': (10.0, 400.0),
                'network_latency_range': (0.05, 4.0),
                'network_bandwidth_range': (8000.0, 200000.0)
            }
        },
        {
            'name': 'extreme_hetero_diamond_t12_p4',
            'workflow_type': WorkflowType.DIAMOND,
            'num_tasks': 12,
            'num_processors': 4,
            'generation_params': {
                'comm_base': 60,
                'computation_range': (2.0, 100.0),
                'processor_compute_range': (15.0, 500.0),
                'network_latency_range': (0.1, 6.0),
                'network_bandwidth_range': (6000.0, 300000.0)
            }
        }
    ]
    
    # 3. 复杂依赖场景
    complex_dependency_configs = [
        {
            'name': 'complex_dep_layered_t20_p5',
            'workflow_type': WorkflowType.LAYERED,
            'num_tasks': 20,
            'num_processors': 5,
            'generation_params': {
                'comm_base': 45,
                'computation_range': (3.0, 60.0),
                'processor_compute_range': (25.0, 180.0),
                'num_layers': 4
            }
        },
        {
            'name': 'complex_dep_montage_t25_p6',
            'workflow_type': WorkflowType.MONTAGE,
            'num_tasks': 25,
            'num_processors': 6,
            'generation_params': {
                'comm_base': 70,
                'computation_range': (5.0, 40.0),
                'processor_compute_range': (30.0, 200.0)
            }
        }
    ]
    
    test_configs.extend(comm_intensive_configs)
    test_configs.extend(heterogeneous_configs)
    test_configs.extend(complex_dependency_configs)
    
    return test_configs

def run_comprehensive_evaluation():
    """运行全面的性能评估"""
    
    print("🚀 启动大规模调度算法性能评估系统")
    print("=" * 80)
    
    # 创建输出目录
    timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
    output_dir = f"comprehensive_evaluation_{timestamp}"
    os.makedirs(output_dir, exist_ok=True)
    
    # 初始化批量测试器
    batch_tester = BatchWorkflowTester()
    
    # 1. 运行全面测试套件
    print("📋 第一阶段: 全面测试套件")
    print("-" * 40)
    
    comprehensive_configs = create_comprehensive_test_suite()
    print(f"生成了 {len(comprehensive_configs)} 个全面测试配置")
    
    comprehensive_results = batch_tester.generate_and_test_batch(
        comprehensive_configs,
        os.path.join(output_dir, "comprehensive_tests")
    )
    
    # 2. 运行针对性测试套件
    print("\n📋 第二阶段: 针对性测试套件")
    print("-" * 40)
    
    # 清空之前的结果
    batch_tester.tester.clear_results()
    
    targeted_configs = create_targeted_test_suite()
    print(f"生成了 {len(targeted_configs)} 个针对性测试配置")
    
    targeted_results = batch_tester.generate_and_test_batch(
        targeted_configs,
        os.path.join(output_dir, "targeted_tests")
    )
    
    # 3. 生成综合报告
    print("\n📊 第三阶段: 生成综合评估报告")
    print("-" * 40)
    
    # 合并所有结果
    all_results = comprehensive_results['results'] + targeted_results['results']
    batch_tester.tester.results = all_results
    
    # 生成最终报告
    final_excel = os.path.join(output_dir, f"final_evaluation_report_{timestamp}.xlsx")
    final_report = os.path.join(output_dir, f"final_evaluation_summary_{timestamp}.txt")
    
    batch_tester.tester.export_to_excel(final_excel, include_detailed=True)
    batch_tester.tester.generate_test_report(final_report)
    
    # 生成统计摘要
    generate_evaluation_summary(all_results, os.path.join(output_dir, f"evaluation_summary_{timestamp}.txt"))
    
    print("\n✅ 大规模性能评估完成！")
    print("=" * 80)
    print(f"📁 结果目录: {output_dir}")
    print(f"📊 最终Excel报告: {final_excel}")
    print(f"📄 最终文本报告: {final_report}")
    print(f"📈 评估摘要: {os.path.join(output_dir, f'evaluation_summary_{timestamp}.txt')}")
    
    return {
        'output_dir': output_dir,
        'final_excel': final_excel,
        'final_report': final_report,
        'total_tests': len(all_results),
        'comprehensive_results': comprehensive_results,
        'targeted_results': targeted_results
    }

def generate_evaluation_summary(results, output_file):
    """生成评估摘要"""
    
    summary_lines = []
    summary_lines.append("=" * 80)
    summary_lines.append("调度算法大规模性能评估摘要")
    summary_lines.append("=" * 80)
    summary_lines.append(f"评估时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
    summary_lines.append(f"总测试数量: {len(results)}")
    summary_lines.append("")
    
    # 算法胜率统计
    algorithm_wins = {'HEFT': 0, 'PEFT': 0, 'PPCFT': 0}
    algorithm_success = {'HEFT': 0, 'PEFT': 0, 'PPCFT': 0}
    total_valid_tests = 0
    
    for result in results:
        # 收集成功的算法结果
        successful_algorithms = {}
        for alg in ['HEFT', 'PEFT', 'PPCFT']:
            if (alg in result['algorithms'] and 
                result['algorithms'][alg]['success']):
                successful_algorithms[alg] = result['algorithms'][alg]['makespan_seconds']
                algorithm_success[alg] += 1
        
        if successful_algorithms:
            total_valid_tests += 1
            best_makespan = min(successful_algorithms.values())
            
            # 找出获胜的算法（考虑并列）
            winners = [alg for alg, makespan in successful_algorithms.items() 
                      if abs(makespan - best_makespan) < 1e-6]
            
            for winner in winners:
                algorithm_wins[winner] += 1 / len(winners)  # 平分胜利
    
    summary_lines.append("🏆 算法胜率统计:")
    summary_lines.append("-" * 40)
    for alg in ['HEFT', 'PEFT', 'PPCFT']:
        win_rate = (algorithm_wins[alg] / total_valid_tests * 100) if total_valid_tests > 0 else 0
        success_rate = (algorithm_success[alg] / len(results) * 100) if results else 0
        summary_lines.append(f"{alg:>6}: 胜率 {win_rate:5.1f}% ({algorithm_wins[alg]:4.1f}/{total_valid_tests}) | "
                           f"成功率 {success_rate:5.1f}% ({algorithm_success[alg]}/{len(results)})")
    
    # 工作流类型分析
    workflow_analysis = {}
    for result in results:
        wf_type = result['metadata'].get('workflow_type', 'unknown')
        if wf_type not in workflow_analysis:
            workflow_analysis[wf_type] = {
                'count': 0,
                'algorithm_wins': {'HEFT': 0, 'PEFT': 0, 'PPCFT': 0}
            }
        
        workflow_analysis[wf_type]['count'] += 1
        
        # 分析该工作流中的获胜算法
        successful_algorithms = {}
        for alg in ['HEFT', 'PEFT', 'PPCFT']:
            if (alg in result['algorithms'] and 
                result['algorithms'][alg]['success']):
                successful_algorithms[alg] = result['algorithms'][alg]['makespan_seconds']
        
        if successful_algorithms:
            best_makespan = min(successful_algorithms.values())
            winners = [alg for alg, makespan in successful_algorithms.items() 
                      if abs(makespan - best_makespan) < 1e-6]
            
            for winner in winners:
                workflow_analysis[wf_type]['algorithm_wins'][winner] += 1 / len(winners)
    
    summary_lines.append("")
    summary_lines.append("📊 工作流类型分析:")
    summary_lines.append("-" * 60)
    for wf_type, analysis in workflow_analysis.items():
        summary_lines.append(f"\n{wf_type} ({analysis['count']} 个测试):")
        for alg in ['HEFT', 'PEFT', 'PPCFT']:
            wins = analysis['algorithm_wins'][alg]
            win_rate = (wins / analysis['count'] * 100) if analysis['count'] > 0 else 0
            summary_lines.append(f"  {alg:>6}: {wins:4.1f} 胜 ({win_rate:5.1f}%)")
    
    # 寻找PEFT和PPCFT的优势场景
    peft_advantages = []
    ppcft_advantages = []
    
    for result in results:
        successful_algorithms = {}
        for alg in ['HEFT', 'PEFT', 'PPCFT']:
            if (alg in result['algorithms'] and 
                result['algorithms'][alg]['success']):
                successful_algorithms[alg] = result['algorithms'][alg]['makespan_seconds']
        
        if len(successful_algorithms) >= 2:
            if ('PEFT' in successful_algorithms and 'HEFT' in successful_algorithms and
                successful_algorithms['PEFT'] < successful_algorithms['HEFT']):
                peft_advantages.append({
                    'name': result['workflow_name'],
                    'type': result['metadata'].get('workflow_type', 'unknown'),
                    'peft_makespan': successful_algorithms['PEFT'],
                    'heft_makespan': successful_algorithms['HEFT'],
                    'improvement': (successful_algorithms['HEFT'] - successful_algorithms['PEFT']) / successful_algorithms['HEFT'] * 100
                })
            
            if ('PPCFT' in successful_algorithms and 'HEFT' in successful_algorithms and
                successful_algorithms['PPCFT'] < successful_algorithms['HEFT']):
                ppcft_advantages.append({
                    'name': result['workflow_name'],
                    'type': result['metadata'].get('workflow_type', 'unknown'),
                    'ppcft_makespan': successful_algorithms['PPCFT'],
                    'heft_makespan': successful_algorithms['HEFT'],
                    'improvement': (successful_algorithms['HEFT'] - successful_algorithms['PPCFT']) / successful_algorithms['HEFT'] * 100
                })
    
    summary_lines.append("")
    summary_lines.append("🎯 算法优势发现:")
    summary_lines.append("-" * 40)
    
    if peft_advantages:
        summary_lines.append(f"\n💡 PEFT优于HEFT的场景 ({len(peft_advantages)} 个):")
        for adv in sorted(peft_advantages, key=lambda x: x['improvement'], reverse=True)[:5]:
            summary_lines.append(f"  {adv['name']} ({adv['type']}): "
                               f"提升 {adv['improvement']:.2f}% "
                               f"({adv['heft_makespan']:.4f}s → {adv['peft_makespan']:.4f}s)")
    else:
        summary_lines.append("\n❌ 未发现PEFT优于HEFT的场景")
    
    if ppcft_advantages:
        summary_lines.append(f"\n💡 PPCFT优于HEFT的场景 ({len(ppcft_advantages)} 个):")
        for adv in sorted(ppcft_advantages, key=lambda x: x['improvement'], reverse=True)[:5]:
            summary_lines.append(f"  {adv['name']} ({adv['type']}): "
                               f"提升 {adv['improvement']:.2f}% "
                               f"({adv['heft_makespan']:.4f}s → {adv['ppcft_makespan']:.4f}s)")
    else:
        summary_lines.append("\n❌ 未发现PPCFT优于HEFT的场景")
    
    # 结论
    summary_lines.append("")
    summary_lines.append("📝 主要结论:")
    summary_lines.append("-" * 40)
    summary_lines.append(f"1. HEFT算法在 {algorithm_wins['HEFT']/total_valid_tests*100:.1f}% 的场景中表现最佳")
    summary_lines.append(f"2. PEFT算法获胜率: {algorithm_wins['PEFT']/total_valid_tests*100:.1f}%")
    summary_lines.append(f"3. PPCFT算法获胜率: {algorithm_wins['PPCFT']/total_valid_tests*100:.1f}%")
    
    if not peft_advantages and not ppcft_advantages:
        summary_lines.append("4. 在所有测试场景中，HEFT都表现出色，证明其稳定性和有效性")
        summary_lines.append("5. PEFT和PPCFT的理论优势在实际测试中未能体现")
    else:
        summary_lines.append("4. 发现了少数PEFT/PPCFT具有优势的特殊场景")
        summary_lines.append("5. 这些优势场景可能具有特定的系统特征或工作负载模式")
    
    summary_content = "\n".join(summary_lines)
    
    with open(output_file, 'w', encoding='utf-8') as f:
        f.write(summary_content)
    
    print(f"📋 评估摘要已保存到: {output_file}")

if __name__ == "__main__":
    # 运行大规模评估
    results = run_comprehensive_evaluation()
    print(f"\n🎉 评估完成！共测试了 {results['total_tests']} 个工作流场景")
