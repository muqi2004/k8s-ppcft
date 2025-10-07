"""
调度算法测试和结果统计系统
支持HEFT、PEFT、PPCFT三种算法的自动化测试
结果自动导出到Excel表格
"""

import requests
import json
import pandas as pd
import os
import time
from typing import Dict, List, Any, Optional
from datetime import datetime
import numpy as np
from dag_generator import DAGGenerator, WorkflowType

class SchedulingTester:
    """调度算法测试器"""
    
    def __init__(self, api_base_url: str = "http://localhost:8080"):
        """
        初始化测试器
        
        Args:
            api_base_url: 调度器API的基础URL
        """
        self.api_base_url = api_base_url
        self.api_endpoint = f"{api_base_url}/api/dag/upload"
        self.algorithms = ["HEFT", "PEFT", "PPCFT"]
        self.results = []
        
    def test_workflow(self, dependency_file: str, performance_file: str, 
                     cluster_file: str, workflow_name: str, 
                     metadata: Dict[str, Any] = None) -> Dict[str, Any]:
        """
        测试单个工作流的所有算法
        
        Args:
            dependency_file: 依赖矩阵文件路径
            performance_file: 性能矩阵文件路径
            cluster_file: 集群配置文件路径
            workflow_name: 工作流名称
            metadata: 工作流元数据
            
        Returns:
            包含所有算法结果的字典
        """
        results = {
            'workflow_name': workflow_name,
            'timestamp': datetime.now().isoformat(),
            'metadata': metadata or {},
            'algorithms': {}
        }
        
        print(f"🧪 测试工作流: {workflow_name}")
        
        for algorithm in self.algorithms:
            print(f"  ⚡ 运行 {algorithm} 算法...")
            
            try:
                result = self._run_single_algorithm(
                    dependency_file, performance_file, cluster_file, algorithm
                )
                results['algorithms'][algorithm] = result
                
                if result['success']:
                    makespan = result['makespan_seconds']
                    print(f"    ✓ {algorithm}: {makespan:.6f}s")
                else:
                    print(f"    ✗ {algorithm}: 失败 - {result.get('error', '未知错误')}")
                    
            except Exception as e:
                print(f"    ✗ {algorithm}: 异常 - {str(e)}")
                results['algorithms'][algorithm] = {
                    'success': False,
                    'error': str(e),
                    'makespan_seconds': float('inf')
                }
            
            # 短暂延迟避免API过载
            time.sleep(0.5)
        
        self.results.append(results)
        return results
    
    def _run_single_algorithm(self, dependency_file: str, performance_file: str,
                             cluster_file: str, algorithm: str) -> Dict[str, Any]:
        """运行单个算法"""
        files = {
            'dependencyMatrix': open(dependency_file, 'rb'),
            'performanceMatrix': open(performance_file, 'rb'),
            'clusterConfig': open(cluster_file, 'rb'),
            'algorithm': (None, algorithm)
        }
        
        try:
            response = requests.post(self.api_endpoint, files=files, timeout=30)
            
            # 关闭文件
            for file_obj in files.values():
                if hasattr(file_obj, 'close'):
                    file_obj.close()
            
            if response.status_code == 200:
                data = response.json()
                
                if 'scheduleResult' in data and data['scheduleResult']:
                    makespan_ns = data['scheduleResult']['makespan']
                    makespan_s = makespan_ns / 1_000_000_000  # 转换为秒
                    
                    return {
                        'success': True,
                        'makespan_nanoseconds': makespan_ns,
                        'makespan_seconds': makespan_s,
                        'num_tasks': len(data['scheduleResult'].get('tasks', [])),
                        'critical_path_length': len(data['scheduleResult'].get('criticalPath', [])),
                        'average_utilization': data['scheduleResult'].get('averageUtilization', 0),
                        'raw_response': data
                    }
                else:
                    return {
                        'success': False,
                        'error': '调度结果为空',
                        'makespan_seconds': float('inf')
                    }
            else:
                return {
                    'success': False,
                    'error': f'HTTP {response.status_code}: {response.text}',
                    'makespan_seconds': float('inf')
                }
                
        except requests.exceptions.RequestException as e:
            return {
                'success': False,
                'error': f'网络请求失败: {str(e)}',
                'makespan_seconds': float('inf')
            }
        except Exception as e:
            return {
                'success': False,
                'error': f'未知错误: {str(e)}',
                'makespan_seconds': float('inf')
            }
    
    def batch_test_directory(self, workflow_dir: str) -> List[Dict[str, Any]]:
        """批量测试目录中的所有工作流"""
        print(f"📁 批量测试目录: {workflow_dir}")
        
        # 查找所有工作流文件组
        workflow_groups = self._find_workflow_groups(workflow_dir)
        
        batch_results = []
        for group_name, files in workflow_groups.items():
            if self._validate_workflow_files(files):
                # 加载元数据
                metadata = {}
                if files.get('metadata'):
                    try:
                        with open(files['metadata'], 'r', encoding='utf-8') as f:
                            metadata = json.load(f)
                    except Exception as e:
                        print(f"⚠️ 无法加载元数据 {files['metadata']}: {e}")
                
                result = self.test_workflow(
                    files['dependency'],
                    files['performance'], 
                    files['cluster'],
                    group_name,
                    metadata
                )
                batch_results.append(result)
            else:
                print(f"⚠️ 跳过不完整的工作流组: {group_name}")
        
        return batch_results
    
    def _find_workflow_groups(self, directory: str) -> Dict[str, Dict[str, str]]:
        """查找目录中的工作流文件组"""
        groups = {}
        
        for filename in os.listdir(directory):
            if filename.startswith('dependency_matrix_'):
                # 提取工作流名称
                workflow_name = filename.replace('dependency_matrix_', '').replace('.txt', '')
                
                if workflow_name not in groups:
                    groups[workflow_name] = {}
                
                groups[workflow_name]['dependency'] = os.path.join(directory, filename)
            
            elif filename.startswith('performance_matrix_'):
                workflow_name = filename.replace('performance_matrix_', '').replace('.txt', '')
                
                if workflow_name not in groups:
                    groups[workflow_name] = {}
                
                groups[workflow_name]['performance'] = os.path.join(directory, filename)
            
            elif filename.startswith('cluster_config_'):
                workflow_name = filename.replace('cluster_config_', '').replace('.json', '')
                
                if workflow_name not in groups:
                    groups[workflow_name] = {}
                
                groups[workflow_name]['cluster'] = os.path.join(directory, filename)
            
            elif filename.startswith('metadata_'):
                workflow_name = filename.replace('metadata_', '').replace('.json', '')
                
                if workflow_name not in groups:
                    groups[workflow_name] = {}
                
                groups[workflow_name]['metadata'] = os.path.join(directory, filename)
        
        return groups
    
    def _validate_workflow_files(self, files: Dict[str, str]) -> bool:
        """验证工作流文件组是否完整"""
        required_files = ['dependency', 'performance', 'cluster']
        return all(key in files and os.path.exists(files[key]) for key in required_files)
    
    def export_to_excel(self, output_file: str, include_detailed: bool = True):
        """导出结果到Excel文件"""
        if not self.results:
            print("⚠️ 没有测试结果可导出")
            return
        
        print(f"📊 导出结果到: {output_file}")
        
        # 创建Excel写入器
        with pd.ExcelWriter(output_file, engine='openpyxl') as writer:
            # 1. 主要结果汇总表
            summary_data = []
            for result in self.results:
                row = {
                    '工作流名称': result['workflow_name'],
                    '测试时间': result['timestamp'],
                    '工作流类型': result['metadata'].get('workflow_type', 'unknown'),
                    '任务数量': result['metadata'].get('num_tasks', 0),
                    '处理器数量': result['metadata'].get('num_processors', 0)
                }
                
                # 添加各算法的makespan
                for algorithm in self.algorithms:
                    if algorithm in result['algorithms']:
                        alg_result = result['algorithms'][algorithm]
                        if alg_result['success']:
                            row[f'{algorithm}_Makespan(s)'] = alg_result['makespan_seconds']
                            row[f'{algorithm}_状态'] = '成功'
                        else:
                            row[f'{algorithm}_Makespan(s)'] = 'ERROR'
                            row[f'{algorithm}_状态'] = '失败'
                    else:
                        row[f'{algorithm}_Makespan(s)'] = 'N/A'
                        row[f'{algorithm}_状态'] = '未测试'
                
                # 计算性能比较
                makespans = []
                for algorithm in self.algorithms:
                    if (algorithm in result['algorithms'] and 
                        result['algorithms'][algorithm]['success']):
                        makespans.append(result['algorithms'][algorithm]['makespan_seconds'])
                
                if makespans:
                    best_makespan = min(makespans)
                    row['最佳Makespan(s)'] = best_makespan
                    
                    # 找出最佳算法
                    best_algorithms = []
                    for algorithm in self.algorithms:
                        if (algorithm in result['algorithms'] and 
                            result['algorithms'][algorithm]['success'] and
                            abs(result['algorithms'][algorithm]['makespan_seconds'] - best_makespan) < 1e-6):
                            best_algorithms.append(algorithm)
                    
                    row['最佳算法'] = ', '.join(best_algorithms)
                    
                    # 计算相对性能
                    for algorithm in self.algorithms:
                        if (algorithm in result['algorithms'] and 
                            result['algorithms'][algorithm]['success']):
                            relative_perf = (result['algorithms'][algorithm]['makespan_seconds'] / best_makespan - 1) * 100
                            row[f'{algorithm}_相对性能(%)'] = f"{relative_perf:.2f}%"
                
                summary_data.append(row)
            
            summary_df = pd.DataFrame(summary_data)
            summary_df.to_excel(writer, sheet_name='测试结果汇总', index=False)
            
            # 2. 算法性能统计表
            stats_data = []
            for algorithm in self.algorithms:
                successful_results = []
                failed_count = 0
                
                for result in self.results:
                    if algorithm in result['algorithms']:
                        if result['algorithms'][algorithm]['success']:
                            successful_results.append(result['algorithms'][algorithm]['makespan_seconds'])
                        else:
                            failed_count += 1
                
                if successful_results:
                    stats_row = {
                        '算法': algorithm,
                        '测试总数': len(self.results),
                        '成功次数': len(successful_results),
                        '失败次数': failed_count,
                        '成功率(%)': f"{len(successful_results) / len(self.results) * 100:.1f}%",
                        '平均Makespan(s)': np.mean(successful_results),
                        '最佳Makespan(s)': np.min(successful_results),
                        '最差Makespan(s)': np.max(successful_results),
                        '标准差': np.std(successful_results),
                        '中位数(s)': np.median(successful_results)
                    }
                else:
                    stats_row = {
                        '算法': algorithm,
                        '测试总数': len(self.results),
                        '成功次数': 0,
                        '失败次数': len(self.results),
                        '成功率(%)': '0.0%',
                        '平均Makespan(s)': 'N/A',
                        '最佳Makespan(s)': 'N/A',
                        '最差Makespan(s)': 'N/A',
                        '标准差': 'N/A',
                        '中位数(s)': 'N/A'
                    }
                
                stats_data.append(stats_row)
            
            stats_df = pd.DataFrame(stats_data)
            stats_df.to_excel(writer, sheet_name='算法性能统计', index=False)
            
            # 3. 工作流类型分析
            workflow_type_stats = {}
            for result in self.results:
                wf_type = result['metadata'].get('workflow_type', 'unknown')
                if wf_type not in workflow_type_stats:
                    workflow_type_stats[wf_type] = {
                        'count': 0,
                        'algorithms': {alg: [] for alg in self.algorithms}
                    }
                
                workflow_type_stats[wf_type]['count'] += 1
                
                for algorithm in self.algorithms:
                    if (algorithm in result['algorithms'] and 
                        result['algorithms'][algorithm]['success']):
                        workflow_type_stats[wf_type]['algorithms'][algorithm].append(
                            result['algorithms'][algorithm]['makespan_seconds']
                        )
            
            wf_type_data = []
            for wf_type, stats in workflow_type_stats.items():
                row = {
                    '工作流类型': wf_type,
                    '测试数量': stats['count']
                }
                
                for algorithm in self.algorithms:
                    results = stats['algorithms'][algorithm]
                    if results:
                        row[f'{algorithm}_平均Makespan(s)'] = np.mean(results)
                        row[f'{algorithm}_最佳Makespan(s)'] = np.min(results)
                    else:
                        row[f'{algorithm}_平均Makespan(s)'] = 'N/A'
                        row[f'{algorithm}_最佳Makespan(s)'] = 'N/A'
                
                wf_type_data.append(row)
            
            wf_type_df = pd.DataFrame(wf_type_data)
            wf_type_df.to_excel(writer, sheet_name='工作流类型分析', index=False)
            
            # 4. 详细结果（如果需要）
            if include_detailed:
                detailed_data = []
                for result in self.results:
                    base_row = {
                        '工作流名称': result['workflow_name'],
                        '测试时间': result['timestamp'],
                        '工作流类型': result['metadata'].get('workflow_type', 'unknown'),
                        '任务数量': result['metadata'].get('num_tasks', 0),
                        '处理器数量': result['metadata'].get('num_processors', 0)
                    }
                    
                    for algorithm in self.algorithms:
                        if algorithm in result['algorithms']:
                            alg_result = result['algorithms'][algorithm]
                            row = base_row.copy()
                            row['算法'] = algorithm
                            row['成功'] = alg_result['success']
                            
                            if alg_result['success']:
                                row['Makespan(s)'] = alg_result['makespan_seconds']
                                row['任务数'] = alg_result.get('num_tasks', 'N/A')
                                row['关键路径长度'] = alg_result.get('critical_path_length', 'N/A')
                                row['平均利用率'] = alg_result.get('average_utilization', 'N/A')
                                row['错误信息'] = ''
                            else:
                                row['Makespan(s)'] = 'ERROR'
                                row['任务数'] = 'N/A'
                                row['关键路径长度'] = 'N/A'
                                row['平均利用率'] = 'N/A'
                                row['错误信息'] = alg_result.get('error', '未知错误')
                            
                            detailed_data.append(row)
                
                detailed_df = pd.DataFrame(detailed_data)
                detailed_df.to_excel(writer, sheet_name='详细测试结果', index=False)
        
        print(f"✅ 结果已导出到: {output_file}")
    
    def generate_test_report(self, output_file: str = None):
        """生成测试报告"""
        if not self.results:
            print("⚠️ 没有测试结果可生成报告")
            return
        
        report_lines = []
        report_lines.append("=" * 80)
        report_lines.append("调度算法测试报告")
        report_lines.append("=" * 80)
        report_lines.append(f"生成时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
        report_lines.append(f"测试数量: {len(self.results)}")
        report_lines.append("")
        
        # 算法性能统计
        report_lines.append("算法性能统计:")
        report_lines.append("-" * 40)
        
        for algorithm in self.algorithms:
            successful_results = []
            failed_count = 0
            wins = 0
            
            for result in self.results:
                if algorithm in result['algorithms']:
                    if result['algorithms'][algorithm]['success']:
                        successful_results.append(result['algorithms'][algorithm]['makespan_seconds'])
                        
                        # 检查是否是最佳算法
                        makespans = []
                        for alg in self.algorithms:
                            if (alg in result['algorithms'] and 
                                result['algorithms'][alg]['success']):
                                makespans.append(result['algorithms'][alg]['makespan_seconds'])
                        
                        if makespans and result['algorithms'][algorithm]['makespan_seconds'] <= min(makespans) + 1e-6:
                            wins += 1
                    else:
                        failed_count += 1
            
            report_lines.append(f"{algorithm}:")
            report_lines.append(f"  成功: {len(successful_results)}/{len(self.results)} ({len(successful_results)/len(self.results)*100:.1f}%)")
            report_lines.append(f"  获胜: {wins} 次")
            
            if successful_results:
                report_lines.append(f"  平均Makespan: {np.mean(successful_results):.6f}s")
                report_lines.append(f"  最佳Makespan: {np.min(successful_results):.6f}s")
            report_lines.append("")
        
        # 工作流类型分析
        workflow_types = {}
        for result in self.results:
            wf_type = result['metadata'].get('workflow_type', 'unknown')
            if wf_type not in workflow_types:
                workflow_types[wf_type] = 0
            workflow_types[wf_type] += 1
        
        report_lines.append("工作流类型分布:")
        report_lines.append("-" * 40)
        for wf_type, count in workflow_types.items():
            report_lines.append(f"{wf_type}: {count} 个")
        report_lines.append("")
        
        # 失败案例分析
        failed_cases = []
        for result in self.results:
            for algorithm in self.algorithms:
                if (algorithm in result['algorithms'] and 
                    not result['algorithms'][algorithm]['success']):
                    failed_cases.append({
                        'workflow': result['workflow_name'],
                        'algorithm': algorithm,
                        'error': result['algorithms'][algorithm].get('error', '未知错误')
                    })
        
        if failed_cases:
            report_lines.append("失败案例:")
            report_lines.append("-" * 40)
            for case in failed_cases[:10]:  # 只显示前10个
                report_lines.append(f"{case['workflow']} - {case['algorithm']}: {case['error']}")
            if len(failed_cases) > 10:
                report_lines.append(f"... 还有 {len(failed_cases) - 10} 个失败案例")
            report_lines.append("")
        
        report_content = "\n".join(report_lines)
        
        if output_file:
            with open(output_file, 'w', encoding='utf-8') as f:
                f.write(report_content)
            print(f"📄 报告已保存到: {output_file}")
        else:
            print(report_content)
    
    def clear_results(self):
        """清空测试结果"""
        self.results = []
        print("🗑️ 测试结果已清空")

# 批量生成和测试工具
class BatchWorkflowTester:
    """批量工作流生成和测试工具"""
    
    def __init__(self, api_base_url: str = "http://localhost:8080"):
        self.generator = DAGGenerator()
        self.tester = SchedulingTester(api_base_url)
    
    def generate_and_test_batch(self, test_configs: List[Dict[str, Any]], 
                               output_dir: str = "batch_test_results"):
        """批量生成和测试工作流"""
        os.makedirs(output_dir, exist_ok=True)
        workflow_dir = os.path.join(output_dir, "generated_workflows")
        os.makedirs(workflow_dir, exist_ok=True)
        
        print(f"🚀 开始批量生成和测试，配置数量: {len(test_configs)}")
        
        # 生成工作流
        for i, config in enumerate(test_configs):
            print(f"📝 生成工作流 {i+1}/{len(test_configs)}: {config['name']}")
            
            workflow_data = self.generator.generate_workflow(
                workflow_type=config['workflow_type'],
                num_tasks=config['num_tasks'],
                num_processors=config['num_processors'],
                **config.get('generation_params', {})
            )
            
            self.generator.save_workflow(workflow_data, workflow_dir, config['name'])
        
        # 测试所有生成的工作流
        print("\n🧪 开始批量测试...")
        self.tester.batch_test_directory(workflow_dir)
        
        # 导出结果
        timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
        excel_file = os.path.join(output_dir, f"test_results_{timestamp}.xlsx")
        report_file = os.path.join(output_dir, f"test_report_{timestamp}.txt")
        
        self.tester.export_to_excel(excel_file)
        self.tester.generate_test_report(report_file)
        
        print(f"\n✅ 批量测试完成！")
        print(f"📊 Excel结果: {excel_file}")
        print(f"📄 文本报告: {report_file}")
        
        return {
            'excel_file': excel_file,
            'report_file': report_file,
            'workflow_dir': workflow_dir,
            'results': self.tester.results
        }

def auto_test_directory_workflows():
    """自动测试当前目录中的所有工作流文件"""
    import os
    import glob
    
    print("🔍 自动检测当前目录中的工作流文件...")
    
    # 查找所有依赖矩阵文件
    dependency_files = glob.glob("dependency_matrix_*.txt")
    
    if not dependency_files:
        print("❌ 当前目录中没有找到工作流文件")
        print("💡 请确保：")
        print("   1. 当前目录包含 dependency_matrix_*.txt 文件")
        print("   2. 对应的 performance_matrix_*.txt 和 cluster_config_*.json 文件存在")
        return
    
    print(f"📋 找到 {len(dependency_files)} 个工作流文件")
    
    # 创建测试器
    tester = SchedulingTester()
    
    # 验证并测试每个工作流
    tested_count = 0
    for dep_file in sorted(dependency_files):
        # 提取工作流名称
        workflow_name = dep_file.replace("dependency_matrix_", "").replace(".txt", "")
        
        # 构建对应文件名
        perf_file = f"performance_matrix_{workflow_name}.txt"
        cluster_file = f"cluster_config_{workflow_name}.json"
        
        # 检查文件是否存在
        if not os.path.exists(perf_file):
            print(f"⚠️ 跳过 {workflow_name}: 缺少 {perf_file}")
            continue
        if not os.path.exists(cluster_file):
            print(f"⚠️ 跳过 {workflow_name}: 缺少 {cluster_file}")
            continue
        
        print(f"\n🧪 [{tested_count + 1}] 测试工作流: {workflow_name}")
        
        try:
            # 测试工作流
            result = tester.test_workflow(dep_file, perf_file, cluster_file, workflow_name)
            
            # 显示结果
            print("   📊 调度结果:")
            best_algorithm = None
            best_makespan = float('inf')
            
            for algorithm, alg_result in result['algorithms'].items():
                if alg_result['success']:
                    makespan = alg_result['makespan_seconds']
                    print(f"     {algorithm:8}: {makespan:8.4f}s")
                    if makespan < best_makespan:
                        best_makespan = makespan
                        best_algorithm = algorithm
                else:
                    print(f"     {algorithm:8}: 失败 - {alg_result.get('error', '未知错误')}")
            
            if best_algorithm:
                print(f"   🏆 最优: {best_algorithm} ({best_makespan:.4f}s)")
            
            tested_count += 1
            
        except Exception as e:
            print(f"   ❌ 测试失败: {e}")
    
    if tested_count > 0:
        print(f"\n📊 导出测试结果...")
        try:
            excel_file = f"test_results_{datetime.now().strftime('%Y%m%d_%H%M%S')}.xlsx"
            report_file = f"test_report_{datetime.now().strftime('%Y%m%d_%H%M%S')}.txt"
            
            tester.export_to_excel(excel_file)
            tester.generate_test_report(report_file)
            
            print(f"✅ 测试完成！共测试 {tested_count} 个工作流")
            print(f"📊 Excel结果: {excel_file}")
            print(f"📄 详细报告: {report_file}")
            
        except Exception as e:
            print(f"❌ 导出结果失败: {e}")
            print(f"✅ 测试完成！共测试 {tested_count} 个工作流")
    else:
        print("❌ 没有成功测试任何工作流")

def interactive_mode():
    """交互式模式"""
    print("🎯 调度算法测试器")
    print("=" * 50)
    print("1. 🔍 自动测试当前目录所有工作流")
    print("2. 🧪 运行预设测试配置")
    print("3. 🔧 手动指定文件测试")
    print("0. 🚪 退出")
    
    choice = input("\n请选择操作 (0-3): ").strip()
    
    if choice == '1':
        auto_test_directory_workflows()
    elif choice == '2':
        run_preset_tests()
    elif choice == '3':
        manual_test_mode()
    elif choice == '0':
        print("👋 退出测试器")
    else:
        print("❌ 无效选择")

def manual_test_mode():
    """手动测试模式"""
    print("\n🔧 手动测试模式")
    print("请输入文件路径:")
    
    dep_file = input("依赖矩阵文件: ").strip()
    perf_file = input("性能矩阵文件: ").strip()
    cluster_file = input("集群配置文件: ").strip()
    name = input("工作流名称 (可选): ").strip() or "manual_test"
    
    if not all(os.path.exists(f) for f in [dep_file, perf_file, cluster_file]):
        print("❌ 某些文件不存在")
        return
    
    tester = SchedulingTester()
    try:
        result = tester.test_workflow(dep_file, perf_file, cluster_file, name)
        print("\n📊 测试结果:")
        for algorithm, alg_result in result['algorithms'].items():
            if alg_result['success']:
                print(f"  {algorithm}: {alg_result['makespan_seconds']:.4f}s")
            else:
                print(f"  {algorithm}: 失败")
    except Exception as e:
        print(f"❌ 测试失败: {e}")

def run_preset_tests():
    """运行预设测试"""
    print("\n🧪 运行预设测试配置...")
    
    # 示例：批量测试配置
    test_configs = [
        {
            'name': 'small_fan_out',
            'workflow_type': WorkflowType.FAN_OUT,
            'num_tasks': 8,
            'num_processors': 3,
            'generation_params': {'comm_base': 20}
        },
        {
            'name': 'medium_tree',
            'workflow_type': WorkflowType.TREE,
            'num_tasks': 15,
            'num_processors': 4,
            'generation_params': {'comm_base': 25, 'branch_factor': 3}
        },
        {
            'name': 'large_montage',
            'workflow_type': WorkflowType.MONTAGE,
            'num_tasks': 25,
            'num_processors': 5,
            'generation_params': {'comm_base': 35}
        }
    ]
    
    # 运行批量测试
    batch_tester = BatchWorkflowTester()
    results = batch_tester.generate_and_test_batch(test_configs)

if __name__ == "__main__":
    import sys
    from datetime import datetime
    
    if len(sys.argv) > 1:
        # 命令行参数模式
        arg = sys.argv[1].lower()
        if arg in ['auto', 'a']:
            auto_test_directory_workflows()
        elif arg in ['preset', 'p']:
            run_preset_tests()
        elif arg in ['help', 'h', '--help']:
            print("🧪 调度算法测试器")
            print("\n使用方法:")
            print("  python3 scheduler_tester.py          # 交互模式")
            print("  python3 scheduler_tester.py auto     # 自动测试当前目录")
            print("  python3 scheduler_tester.py preset   # 运行预设测试")
            print("  python3 scheduler_tester.py help     # 显示帮助")
        else:
            print(f"❌ 未知参数: {arg}")
            print("使用 'python3 scheduler_tester.py help' 查看帮助")
    else:
        # 默认交互模式
        interactive_mode()
    
    print("批量测试完成！")
