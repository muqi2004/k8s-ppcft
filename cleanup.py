#!/usr/bin/env python3
"""
DAG生成器清理工具
快速清理生成的数据，方便进行实验
"""

import os
import shutil
import glob
import sys
from datetime import datetime

def format_size(size_bytes):
    """格式化文件大小"""
    if size_bytes == 0:
        return "0 B"
    
    size_names = ["B", "KB", "MB", "GB"]
    i = 0
    while size_bytes >= 1024 and i < len(size_names) - 1:
        size_bytes /= 1024.0
        i += 1
    
    return f"{size_bytes:.1f} {size_names[i]}"

def get_directory_size(path):
    """获取目录大小"""
    total_size = 0
    try:
        for dirpath, dirnames, filenames in os.walk(path):
            for filename in filenames:
                filepath = os.path.join(dirpath, filename)
                try:
                    total_size += os.path.getsize(filepath)
                except (OSError, FileNotFoundError):
                    pass
    except (OSError, FileNotFoundError):
        pass
    return total_size

def show_status():
    """显示当前目录状态"""
    print("📋 当前目录状态")
    print("=" * 40)
    
    protected_files = [
        "dag_generator.py", "scheduler_tester.py", "comprehensive_evaluator.py",
        "demo.py", "generate_samples.py", "README.md", "SOLUTION_SUMMARY.md",
        "requirements.txt", "cleanup.py"
    ]
    
    print("\\n🔧 核心文件:")
    for file in protected_files:
        if os.path.exists(file):
            size = os.path.getsize(file)
            print(f"   ✅ {file} ({format_size(size)})")
    
    print("\\n📁 生成的目录:")
    found_dirs = False
    for item in sorted(os.listdir('.')):
        if os.path.isdir(item) and not item.startswith('.'):
            if any(item.startswith(prefix) for prefix in ['sample_workflows_', 'demo_output', 'test_output', 'comprehensive_evaluation_']):
                size = get_directory_size(item)
                print(f"   📁 {item}/ ({format_size(size)})")
                found_dirs = True
    
    if not found_dirs:
        print("   (无生成的目录)")
    
    print("\\n📄 结果文件:")
    found_files = False
    for pattern in ["*.xlsx", "*_report_*.txt", "*_summary_*.txt", "*.png", "*.pdf"]:
        for file in glob.glob(pattern):
            if os.path.isfile(file):
                size = os.path.getsize(file)
                print(f"   📄 {file} ({format_size(size)})")
                found_files = True
    
    if not found_files:
        print("   (无结果文件)")

def clean_workflows():
    """清理工作流数据"""
    print("📁 清理生成的工作流...")
    patterns = ["sample_workflows_*", "generated_workflows*", "test_workflows_*"]
    return clean_patterns(patterns)

def clean_demo():
    """清理演示数据"""
    print("🧪 清理演示数据...")
    patterns = ["demo_output*", "test_output*"]
    return clean_patterns(patterns)

def clean_results():
    """清理结果文件"""
    print("📊 清理结果文件...")
    patterns = ["*.xlsx", "*_report_*.txt", "*_summary_*.txt", "batch_test_results.*", "test_results_*.xlsx", "evaluation_*.txt"]
    return clean_patterns(patterns)

def clean_visual():
    """清理可视化文件"""
    print("🖼️ 清理可视化文件...")
    patterns = ["*.png", "*.jpg", "*.jpeg", "*.pdf", "*_visualization.*", "*_dag.*"]
    return clean_patterns(patterns)

def clean_temp():
    """清理临时文件"""
    print("🗑️ 清理临时文件...")
    patterns = ["*.tmp", "*.temp", "*.log", "__pycache__", "*.pyc", ".DS_Store"]
    return clean_patterns(patterns)

def clean_patterns(patterns):
    """清理匹配的模式"""
    cleaned = 0
    total_size = 0
    
    for pattern in patterns:
        for item in glob.glob(pattern):
            try:
                if os.path.isdir(item):
                    size = get_directory_size(item)
                    shutil.rmtree(item)
                    print(f"   ✅ 删除目录: {item} ({format_size(size)})")
                    total_size += size
                elif os.path.isfile(item):
                    size = os.path.getsize(item)
                    os.remove(item)
                    print(f"   ✅ 删除文件: {item} ({format_size(size)})")
                    total_size += size
                cleaned += 1
            except Exception as e:
                print(f"   ❌ 删除失败 {item}: {e}")
    
    if cleaned == 0:
        print("   ✅ 没有找到需要清理的内容")
    else:
        print(f"   🎉 清理完成，共删除 {cleaned} 项，释放 {format_size(total_size)}")
    
    return cleaned

def clean_all():
    """全面清理"""
    print("🧽 全面清理 (除核心文件外)")
    print("=" * 50)
    
    total_cleaned = 0
    total_cleaned += clean_workflows()
    total_cleaned += clean_demo() 
    total_cleaned += clean_results()
    total_cleaned += clean_visual()
    total_cleaned += clean_temp()
    
    # 清理评估数据
    print("🗂️ 清理评估数据...")
    patterns = ["comprehensive_evaluation_*", "batch_test_results*", "performance_analysis_*"]
    total_cleaned += clean_patterns(patterns)
    
    print("\\n" + "=" * 50)
    if total_cleaned > 0:
        print(f"🎉 全面清理完成！共删除 {total_cleaned} 项")
    else:
        print("✅ 目录已经很干净了！")

def interactive_menu():
    """交互式菜单"""
    while True:
        print("\\n🧹 DAG生成器清理工具")
        print("=" * 40)
        print("1. 📁 清理生成的工作流")
        print("2. 🧪 清理演示数据")
        print("3. 📊 清理结果文件")
        print("4. 🖼️ 清理可视化文件")
        print("5. 🗑️ 清理临时文件")
        print("6. 🧽 全面清理")
        print("7. 📋 查看当前状态")
        print("0. 🚪 退出")
        
        choice = input("\\n请选择操作 (0-7): ").strip()
        
        if choice == '0':
            print("👋 退出清理工具")
            break
        elif choice == '1':
            clean_workflows()
        elif choice == '2':
            clean_demo()
        elif choice == '3':
            clean_results()
        elif choice == '4':
            clean_visual()
        elif choice == '5':
            clean_temp()
        elif choice == '6':
            confirm = input("⚠️ 确认执行全面清理？(y/N): ").strip().lower()
            if confirm in ['y', 'yes', '是']:
                clean_all()
            else:
                print("❌ 已取消全面清理")
        elif choice == '7':
            show_status()
        else:
            print("❌ 无效选择，请重试")

def main():
    """主函数"""
    if len(sys.argv) == 1:
        # 无参数，启动交互模式
        interactive_menu()
    else:
        # 命令行参数模式
        arg = sys.argv[1].lower()
        
        if arg in ['-h', '--help', 'help']:
            print("🧹 DAG生成器清理工具")
            print("\\n使用方法:")
            print("  python3 cleanup.py              # 交互模式")
            print("  python3 cleanup.py workflows    # 清理工作流")
            print("  python3 cleanup.py demo         # 清理演示数据")
            print("  python3 cleanup.py results      # 清理结果文件")
            print("  python3 cleanup.py visual       # 清理可视化文件")
            print("  python3 cleanup.py temp         # 清理临时文件")
            print("  python3 cleanup.py all          # 全面清理")
            print("  python3 cleanup.py status       # 查看状态")
        elif arg == 'workflows':
            clean_workflows()
        elif arg == 'demo':
            clean_demo()
        elif arg == 'results':
            clean_results()
        elif arg == 'visual':
            clean_visual()
        elif arg == 'temp':
            clean_temp()
        elif arg == 'all':
            clean_all()
        elif arg == 'status':
            show_status()
        else:
            print(f"❌ 未知参数: {arg}")
            print("使用 'python3 cleanup.py --help' 查看帮助")

if __name__ == "__main__":
    main()