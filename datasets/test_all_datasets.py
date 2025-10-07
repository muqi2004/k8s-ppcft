#!/usr/bin/env python3
"""
测试所有公开数据集的脚本
用于验证Montage、CyberShake、Epigenomics等科学工作流数据集
"""

import requests
import json
import time
import os

def test_dataset(dataset_name, dataset_path, algorithms=['HEFT', 'PEFT', 'PPCFT']):
    """测试单个数据集在不同算法下的性能"""
    print(f"\n🔍 测试数据集: {dataset_name}")
    print("=" * 60)
    
    results = {}
    
    for algorithm in algorithms:
        data = {'algorithm': algorithm}
        files = {
            'dependencyMatrix': open(f'{dataset_path}/dependency_matrix.txt', 'rb'),
            'performanceMatrix': open(f'{dataset_path}/performance_matrix.txt', 'rb'),
            'clusterConfig': open(f'{dataset_path}/cluster_config.json', 'rb')
        }
        
        try:
            print(f"  📊 运行 {algorithm} 算法...")
            
            response = requests.post('http://localhost:8080/api/dag/upload', 
                                   files=files, data=data, timeout=60)
            
            if response.status_code == 200:
                result = response.json()
                schedule_result = result.get('scheduleResult', {})
                tasks = schedule_result.get('tasks', [])
                makespan = schedule_result.get('makespan', 0)
                makespan_seconds = makespan / 1000000000 if makespan > 0 else 0
                
                results[algorithm] = {
                    'makespan': makespan_seconds,
                    'tasks': len(tasks),
                    'status': 'success'
                }
                
                print(f"    ✅ {algorithm}: {makespan_seconds:.2f}s ({len(tasks)}任务)")
                
            else:
                results[algorithm] = {
                    'status': 'error',
                    'code': response.status_code
                }
                print(f"    ❌ {algorithm}: HTTP {response.status_code}")
                
        except Exception as e:
            results[algorithm] = {
                'status': 'exception',
                'error': str(e)
            }
            print(f"    ❌ {algorithm}: {e}")
        finally:
            for f in files.values():
                if hasattr(f, 'close'):
                    f.close()
        
        time.sleep(1)  # 避免请求过快
    
    # 找出最优算法
    successful_results = [(alg, res) for alg, res in results.items() 
                         if res['status'] == 'success']
    
    if len(successful_results) > 1:
        best_algorithm, best_result = min(successful_results, key=lambda x: x[1]['makespan'])
        print(f"  🏆 最优算法: {best_algorithm} ({best_result['makespan']:.2f}s)")
        
        # 计算性能差异
        for alg, res in successful_results:
            if alg != best_algorithm:
                diff = ((res['makespan'] - best_result['makespan']) / best_result['makespan']) * 100
                print(f"    📈 {alg} 比 {best_algorithm} 慢 {diff:.1f}%")
    
    return results

def main():
    """主测试函数"""
    print("🧪 公开科学工作流数据集测试")
    print("=" * 80)
    
    # 检查数据集目录
    base_dir = os.path.dirname(os.path.abspath(__file__))
    
    datasets = [
        {
            'name': 'Montage-25 (天文图像处理)',
            'path': f'{base_dir}/montage-25',
            'description': 'NASA天文图像镶嵌工作流，25个任务，计算密集型'
        },
        {
            'name': 'CyberShake-30 (地震分析)',
            'path': f'{base_dir}/cybershake-30',
            'description': 'SCEC地震危险性分析工作流，30个任务，数据密集型'
        },
        {
            'name': 'Epigenomics-24 (基因组分析)',
            'path': f'{base_dir}/epigenomics-24',
            'description': 'USC基因组学数据分析工作流，24个任务，数据处理密集型'
        }
    ]
    
    all_results = {}
    
    for dataset in datasets:
        if os.path.exists(dataset['path']):
            try:
                results = test_dataset(dataset['name'], dataset['path'])
                all_results[dataset['name']] = results
                print(f"  📝 {dataset['description']}")
            except Exception as e:
                print(f"❌ 数据集 {dataset['name']} 测试失败: {e}")
        else:
            print(f"⚠️  数据集目录不存在: {dataset['path']}")
    
    # 汇总结果
    print("\n📊 数据集测试汇总")
    print("=" * 80)
    print(f"{'数据集':<25} | {'算法':<6} | {'Makespan':<12} | {'任务数':<6} | {'状态'}")
    print("-" * 80)
    
    for dataset_name, results in all_results.items():
        for algorithm, result in results.items():
            if result['status'] == 'success':
                makespan = f"{result['makespan']:.2f}s"
                tasks = str(result['tasks'])
                status = "✅正常"
            else:
                makespan = "--"
                tasks = "--"
                status = f"❌{result['status']}"
            
            print(f"{dataset_name:<25} | {algorithm:<6} | {makespan:<12} | {tasks:<6} | {status}")
    
    # 性能排名
    print("\n🏆 各数据集最优算法")
    print("-" * 50)
    
    for dataset_name, results in all_results.items():
        successful_results = [(alg, res) for alg, res in results.items() 
                            if res['status'] == 'success']
        
        if successful_results:
            best_algorithm, best_result = min(successful_results, key=lambda x: x[1]['makespan'])
            print(f"{dataset_name}: {best_algorithm} ({best_result['makespan']:.2f}s)")
        else:
            print(f"{dataset_name}: 无有效结果")
    
    print(f"\n📚 数据集说明:")
    print("- 所有数据集都基于真实的科学计算项目")
    print("- 依赖关系已修正，确保DAG结构正确")
    print("- 支持HEFT、PEFT、PPCFT算法测试")
    print("- 详细信息请查看各数据集目录下的README.md")

if __name__ == "__main__":
    main()
