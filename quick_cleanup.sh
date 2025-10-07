#!/bin/bash
# DAG生成器快速清理脚本
# 使用方法: ./quick_cleanup.sh [选项]

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 打印带颜色的消息
print_info() {
    echo -e "${BLUE}ℹ️  $1${NC}"
}

print_success() {
    echo -e "${GREEN}✅ $1${NC}"
}

print_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

print_error() {
    echo -e "${RED}❌ $1${NC}"
}

# 显示帮助信息
show_help() {
    echo "🧹 DAG生成器快速清理脚本"
    echo ""
    echo "使用方法:"
    echo "  ./quick_cleanup.sh [选项]"
    echo ""
    echo "选项:"
    echo "  -h, --help           显示此帮助信息"
    echo "  -s, --status         显示当前目录状态"
    echo "  -w, --workflows      只清理生成的工作流"
    echo "  -d, --demo           只清理演示数据"
    echo "  -r, --results        只清理测试结果"
    echo "  -t, --temp           只清理临时文件"
    echo "  -v, --visual         只清理可视化文件"
    echo "  -f, --full           全面清理 (交互确认)"
    echo "  --dry-run            模拟清理 (不实际删除)"
    echo ""
    echo "示例:"
    echo "  ./quick_cleanup.sh --status        # 查看当前状态"
    echo "  ./quick_cleanup.sh --workflows     # 只清理工作流"
    echo "  ./quick_cleanup.sh --full          # 全面清理"
    echo "  ./quick_cleanup.sh --dry-run -f    # 模拟全面清理"
}

# 获取目录大小
get_dir_size() {
    if [ -d "$1" ]; then
        du -sh "$1" 2>/dev/null | cut -f1 || echo "0B"
    else
        echo "0B"
    fi
}

# 获取文件大小
get_file_size() {
    if [ -f "$1" ]; then
        ls -lh "$1" | awk '{print $5}' || echo "0B"
    else
        echo "0B"
    fi
}

# 显示当前状态
show_status() {
    print_info "当前目录状态"
    echo "============================================"
    
    # 核心文件
    echo ""
    print_info "🔧 核心文件:"
    for file in dag_generator.py scheduler_tester.py comprehensive_evaluator.py demo.py generate_samples.py README.md SOLUTION_SUMMARY.md requirements.txt cleanup.py; do
        if [ -f "$file" ]; then
            size=$(get_file_size "$file")
            print_success "   $file ($size)"
        fi
    done
    
    # 生成的目录
    echo ""
    print_info "📁 生成的目录:"
    found_dirs=false
    for pattern in "sample_workflows_*" "demo_output*" "test_output*" "comprehensive_evaluation_*"; do
        for dir in $pattern; do
            if [ -d "$dir" ]; then
                size=$(get_dir_size "$dir")
                echo "   📁 $dir ($size)"
                found_dirs=true
            fi
        done
    done
    
    if [ "$found_dirs" = false ]; then
        print_success "   (无生成的目录)"
    fi
    
    # 结果文件
    echo ""
    print_info "📊 结果文件:"
    found_files=false
    for pattern in "*.xlsx" "*_report_*.txt" "*_summary_*.txt"; do
        for file in $pattern; do
            if [ -f "$file" ]; then
                size=$(get_file_size "$file")
                echo "   📄 $file ($size)"
                found_files=true
            fi
        done
    done
    
    if [ "$found_files" = false ]; then
        print_success "   (无结果文件)"
    fi
}

# 清理函数
cleanup_patterns() {
    local patterns=("$@")
    local count=0
    local dry_run=${dry_run:-false}
    
    for pattern in "${patterns[@]}"; do
        for item in $pattern; do
            if [ -e "$item" ]; then
                if [ "$dry_run" = true ]; then
                    if [ -d "$item" ]; then
                        size=$(get_dir_size "$item")
                        print_info "   [模拟] 删除目录: $item ($size)"
                    else
                        size=$(get_file_size "$item")
                        print_info "   [模拟] 删除文件: $item ($size)"
                    fi
                else
                    if [ -d "$item" ]; then
                        size=$(get_dir_size "$item")
                        rm -rf "$item"
                        print_success "   删除目录: $item ($size)"
                    else
                        size=$(get_file_size "$item")
                        rm -f "$item"
                        print_success "   删除文件: $item ($size)"
                    fi
                fi
                ((count++))
            fi
        done
    done
    
    if [ $count -eq 0 ]; then
        print_success "没有找到需要清理的内容"
    else
        if [ "$dry_run" = true ]; then
            print_info "模拟清理完成，共 $count 项"
        else
            print_success "清理完成，共删除 $count 项"
        fi
    fi
}

# 清理工作流
cleanup_workflows() {
    print_info "清理生成的工作流..."
    cleanup_patterns "sample_workflows_*" "generated_workflows*" "test_workflows_*"
}

# 清理演示数据
cleanup_demo() {
    print_info "清理演示数据..."
    cleanup_patterns "demo_output*" "test_output*"
}

# 清理测试结果
cleanup_results() {
    print_info "清理测试结果..."
    cleanup_patterns "*.xlsx" "*_report_*.txt" "*_summary_*.txt" "batch_test_results.*" "test_results_*.xlsx" "evaluation_*.txt"
}

# 清理临时文件
cleanup_temp() {
    print_info "清理临时文件..."
    cleanup_patterns "*.tmp" "*.temp" "*.log" "__pycache__" "*.pyc" ".DS_Store"
}

# 清理可视化文件
cleanup_visual() {
    print_info "清理可视化文件..."
    cleanup_patterns "*.png" "*.jpg" "*.jpeg" "*.pdf" "*_visualization.*" "*_dag.*"
}

# 全面清理
cleanup_full() {
    print_warning "全面清理将删除所有生成的数据！"
    echo ""
    print_info "将清理以下内容:"
    echo "  • 生成的工作流目录"
    echo "  • 演示和测试数据"
    echo "  • 测试结果文件"
    echo "  • 评估数据"
    echo "  • 可视化文件"
    echo "  • 临时文件"
    echo ""
    print_success "保留的核心文件:"
    echo "  • dag_generator.py"
    echo "  • scheduler_tester.py"
    echo "  • comprehensive_evaluator.py"
    echo "  • demo.py"
    echo "  • README.md 等文档"
    echo ""
    
    if [ "$dry_run" != true ]; then
        read -p "确认执行全面清理？(y/N): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            print_error "已取消清理"
            exit 0
        fi
    fi
    
    print_info "开始全面清理..."
    cleanup_patterns "sample_workflows_*" "demo_output*" "test_output*" "comprehensive_evaluation_*" "batch_test_results*" "generated_workflows*" "*.xlsx" "*_report_*.txt" "*_summary_*.txt" "*.png" "*.jpg" "*.jpeg" "*.pdf" "*_visualization.*" "*.tmp" "*.temp" "*.log" "__pycache__" "*.pyc" ".DS_Store"
}

# 主逻辑
main() {
    local dry_run=false
    
    # 解析命令行参数
    while [[ $# -gt 0 ]]; do
        case $1 in
            -h|--help)
                show_help
                exit 0
                ;;
            -s|--status)
                show_status
                exit 0
                ;;
            -w|--workflows)
                cleanup_workflows
                exit 0
                ;;
            -d|--demo)
                cleanup_demo
                exit 0
                ;;
            -r|--results)
                cleanup_results
                exit 0
                ;;
            -t|--temp)
                cleanup_temp
                exit 0
                ;;
            -v|--visual)
                cleanup_visual
                exit 0
                ;;
            -f|--full)
                cleanup_full
                exit 0
                ;;
            --dry-run)
                dry_run=true
                export dry_run
                shift
                ;;
            *)
                print_error "未知选项: $1"
                show_help
                exit 1
                ;;
        esac
        shift
    done
    
    # 如果没有参数，显示帮助
    show_help
}

# 运行主函数
main "$@"
