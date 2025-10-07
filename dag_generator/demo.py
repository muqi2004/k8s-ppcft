#!/usr/bin/env python3
"""
快速示例脚本
演示如何使用DAG生成器和调度测试器
"""

from dag_generator import DAGGenerator, WorkflowType
from scheduler_tester import SchedulingTester, BatchWorkflowTester
import os

def demo_single_workflow():
    """演示单个工作流的生成和测试"""
    print("🎯 演示1: 单个工作流生成和测试")
    print("-" * 50)
    
    # 1. 生成工作流
    generator = DAGGenerator(seed=42)
    
    workflow_data = generator.generate_workflow(
        workflow_type=WorkflowType.TREE,
        num_tasks=12,
        num_processors=3,
        comm_base=20,
        computation_range=(2.0, 25.0)
    )
    
    # 2. 保存工作流
    os.makedirs("demo_output", exist_ok=True)
    files = generator.save_workflow(workflow_data, "demo_output", "demo_tree")
    
    print(f"✅ 工作流已生成并保存:")
    for key, file_path in files.items():
        print(f"   {key}: {file_path}")
    
    # 3. 可视化DAG
    try:
        generator.visualize_dag(
            workflow_data['dependency_matrix'], 
            "demo_output/demo_tree_visualization.png"
        )
        print("✅ DAG可视化已保存到: demo_output/demo_tree_visualization.png")
    except Exception as e:
        print(f"⚠️ DAG可视化失败: {e}")
    
    # 4. 测试工作流
    print("\n🧪 开始测试调度算法...")
    tester = SchedulingTester()
    
    try:
        result = tester.test_workflow(
            files['dependency_file'],
            files['performance_file'],
            files['cluster_file'],
            "demo_tree"
        )
        
        print("✅ 测试完成！结果:")
        for algorithm, alg_result in result['algorithms'].items():
            if alg_result['success']:
                print(f"   {algorithm}: {alg_result['makespan_seconds']:.6f}s")
            else:
                print(f"   {algorithm}: 失败 - {alg_result.get('error', '未知错误')}")
        
        # 导出Excel结果
        tester.export_to_excel("demo_output/demo_results.xlsx")
        print("✅ 详细结果已导出到: demo_output/demo_results.xlsx")
        
    except Exception as e:
        print(f"❌ 测试失败: {e}")
        print("请确保调度器API服务正在运行 (http://localhost:8080)")

def demo_batch_testing():
    """演示批量工作流测试"""
    print("\n🎯 演示2: 批量工作流测试")
    print("-" * 50)
    
    # 定义多个测试配置
    test_configs = [
        {
            'name': 'small_fan_out',
            'workflow_type': WorkflowType.FAN_OUT,
            'num_tasks': 8,
            'num_processors': 3,
            'generation_params': {'comm_base': 15}
        },
        {
            'name': 'medium_pipeline',
            'workflow_type': WorkflowType.PIPELINE,
            'num_tasks': 10,
            'num_processors': 3,
            'generation_params': {'comm_base': 25}
        },
        {
            'name': 'complex_diamond',
            'workflow_type': WorkflowType.DIAMOND,
            'num_tasks': 12,
            'num_processors': 4,
            'generation_params': {'comm_base': 30}
        }
    ]
    
    print(f"📋 准备测试 {len(test_configs)} 个工作流配置")
    
    # 运行批量测试
    batch_tester = BatchWorkflowTester()
    
    try:
        results = batch_tester.generate_and_test_batch(
            test_configs,
            "demo_output/batch_test"
        )
        
        print("✅ 批量测试完成！")
        print(f"📊 Excel结果: {results['excel_file']}")
        print(f"📄 文本报告: {results['report_file']}")
        
    except Exception as e:
        print(f"❌ 批量测试失败: {e}")
        print("请确保调度器API服务正在运行 (http://localhost:8080)")

def demo_workflow_types():
    """演示不同工作流类型的生成"""
    print("\n🎯 演示3: 不同工作流类型展示")
    print("-" * 50)
    
    generator = DAGGenerator(seed=123)
    
    # 展示各种工作流类型
    workflow_types = [
        (WorkflowType.FAN_OUT, "扇出型"),
        (WorkflowType.PIPELINE, "流水线型"),
        (WorkflowType.DIAMOND, "钻石型"),
        (WorkflowType.TREE, "树型"),
        (WorkflowType.MONTAGE, "天文图像处理"),
    ]
    
    os.makedirs("demo_output/workflow_types", exist_ok=True)
    
    for wf_type, description in workflow_types:
        print(f"📝 生成 {description} 工作流...")
        
        try:
            workflow_data = generator.generate_workflow(
                workflow_type=wf_type,
                num_tasks=10,
                num_processors=3,
                comm_base=20
            )
            
            # 保存工作流
            files = generator.save_workflow(
                workflow_data, 
                "demo_output/workflow_types", 
                f"{wf_type.value}_demo"
            )
            
            # 尝试可视化
            try:
                generator.visualize_dag(
                    workflow_data['dependency_matrix'],
                    f"demo_output/workflow_types/{wf_type.value}_demo.png"
                )
                print(f"   ✅ {description} - 已生成并可视化")
            except:
                print(f"   ✅ {description} - 已生成 (可视化跳过)")
                
        except Exception as e:
            print(f"   ❌ {description} - 生成失败: {e}")

def main():
    """主函数"""
    print("🚀 DAG生成器和调度测试器演示")
    print("=" * 80)
    
    # 检查输出目录
    if not os.path.exists("demo_output"):
        os.makedirs("demo_output")
    
    # 运行演示
    demo_single_workflow()
    demo_batch_testing()
    demo_workflow_types()
    
    print("\n🎉 演示完成！")
    print("=" * 80)
    print("📁 所有演示文件已保存到 'demo_output' 目录")
    print("💡 提示: 查看生成的Excel文件获取详细的测试结果分析")
    
    # 提供下一步建议
    print("\n📚 下一步建议:")
    print("1. 查看 demo_output/ 目录中的生成文件")
    print("2. 打开 Excel 文件查看详细的性能对比")
    print("3. 修改 test_configs 尝试不同的工作流配置")
    print("4. 运行 comprehensive_evaluator.py 进行大规模测试")

if __name__ == "__main__":
    main()
