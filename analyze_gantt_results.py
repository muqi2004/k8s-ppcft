#!/usr/bin/env python3
import json
from datetime import datetime

def parse_time(time_str):
    """解析时间字符串为datetime对象"""
    # 处理特殊的零时间
    if time_str == "0001-01-01T00:00:00Z":
        return datetime(2025, 1, 1, 0, 0, 0)
    
    if '.' in time_str:
        base_time, fraction_and_z = time_str.split('.')
        fraction = fraction_and_z.rstrip('Z')
        if len(fraction) > 6:
            fraction = fraction[:6]
        time_str = f"{base_time}.{fraction}Z"
        return datetime.strptime(time_str, "%Y-%m-%dT%H:%M:%S.%fZ")
    else:
        return datetime.strptime(time_str, "%Y-%m-%dT%H:%M:%SZ")

def analyze_gantt_chart(file_path, algorithm_name):
    """分析甘特图结果"""
    with open(file_path, 'r') as f:
        data = json.load(f)
    
    schedule_result = data['scheduleResult']
    tasks = schedule_result['tasks']
    makespan_ns = schedule_result['makespan']
    makespan_s = makespan_ns / 1_000_000_000.0
    
    print(f"\n{'='*60}")
    print(f"🔍 {algorithm_name} 算法甘特图分析")
    print(f"{'='*60}")
    print(f"📊 总完成时间 (Makespan): {makespan_s:.2f}s")
    print(f"📋 任务总数: {len(tasks)}")
    print(f"⚡ 平均利用率: {schedule_result.get('averageUtilization', 'N/A'):.4f}")
    
    # 按节点分组任务
    nodes = {}
    for task in tasks:
        node = task['nodeName']
        if node not in nodes:
            nodes[node] = []
        nodes[node].append({
            'taskId': task['taskId'],
            'taskName': task['taskName'],
            'startTime': parse_time(task['startTime']),
            'endTime': parse_time(task['endTime']),
            'duration': (parse_time(task['endTime']) - parse_time(task['startTime'])).total_seconds(),
            'cpuUsage': task['cpuUsage'],
            'memoryUsage': task['memoryUsage'],
            'gpuUsage': task['gpuUsage'],
            'dependencies': task.get('dependencies', [])
        })
    
    print(f"\n🏗️  节点任务分配:")
    for node, node_tasks in nodes.items():
        print(f"\n  📍 {node}: {len(node_tasks)} 个任务")
        sorted_tasks = sorted(node_tasks, key=lambda x: x['startTime'])
        
        for task in sorted_tasks:
            start_str = task['startTime'].strftime('%H:%M:%S.%f')[:-3]
            end_str = task['endTime'].strftime('%H:%M:%S.%f')[:-3]
            print(f"    🔹 任务{task['taskId']}: {start_str} - {end_str} ({task['duration']:.1f}s)")
            print(f"       资源: CPU={task['cpuUsage']}, 内存={task['memoryUsage']}MB, GPU={task['gpuUsage']}")
    
    # 分析并发执行
    print(f"\n🔄 并发执行分析:")
    concurrent_pairs = []
    total_concurrent_time = 0
    
    for node, node_tasks in nodes.items():
        node_concurrent = []
        for i, task1 in enumerate(node_tasks):
            for j, task2 in enumerate(node_tasks):
                if i < j:
                    # 检查时间重叠
                    overlap_start = max(task1['startTime'], task2['startTime'])
                    overlap_end = min(task1['endTime'], task2['endTime'])
                    if overlap_start < overlap_end:
                        overlap_duration = (overlap_end - overlap_start).total_seconds()
                        concurrent_info = {
                            'node': node,
                            'task1': task1['taskId'],
                            'task2': task2['taskId'],
                            'overlap_duration': overlap_duration,
                            'total_cpu': task1['cpuUsage'] + task2['cpuUsage'],
                            'total_memory': task1['memoryUsage'] + task2['memoryUsage'],
                            'total_gpu': task1['gpuUsage'] + task2['gpuUsage'],
                            'overlap_start': overlap_start,
                            'overlap_end': overlap_end
                        }
                        concurrent_pairs.append(concurrent_info)
                        node_concurrent.append(concurrent_info)
                        total_concurrent_time += overlap_duration
        
        if node_concurrent:
            print(f"\n  📍 {node} 节点并发情况:")
            for pair in node_concurrent:
                start_str = pair['overlap_start'].strftime('%H:%M:%S.%f')[:-3]
                end_str = pair['overlap_end'].strftime('%H:%M:%S.%f')[:-3]
                print(f"    🔄 任务{pair['task1']} ⚡ 任务{pair['task2']}: {start_str} - {end_str} ({pair['overlap_duration']:.1f}s)")
                print(f"       合计资源: CPU={pair['total_cpu']}, 内存={pair['total_memory']}MB, GPU={pair['total_gpu']}")
        else:
            print(f"\n  📍 {node} 节点: 无并发执行")
    
    # 甘特图时间线分析
    print(f"\n📈 甘特图时间线分析:")
    if 'ganttChart' in data and 'timeline' in data['ganttChart']:
        timeline = data['ganttChart']['timeline']
        print(f"  📊 时间段数量: {len(timeline)}")
        
        max_concurrent = 0
        max_concurrent_time = None
        
        for i, segment in enumerate(timeline):
            task_count = len(segment['tasks'])
            if task_count > max_concurrent:
                max_concurrent = task_count
                max_concurrent_time = segment['startTime']
            
            if task_count > 1:  # 只显示有并发的时间段
                start_str = parse_time(segment['startTime']).strftime('%H:%M:%S.%f')[:-3]
                end_str = parse_time(segment['endTime']).strftime('%H:%M:%S.%f')[:-3]
                duration = segment['duration'] / 1_000_000_000.0
                print(f"    🕒 {start_str} - {end_str} ({duration:.1f}s): {task_count}个并发任务")
                for task in segment['tasks']:
                    print(f"       - 任务{task['taskId']} @ {task['nodeName']}")
        
        if max_concurrent_time:
            max_time_str = parse_time(max_concurrent_time).strftime('%H:%M:%S.%f')[:-3]
            print(f"  🏆 最大并发度: {max_concurrent} 个任务 (时间: {max_time_str})")
    
    print(f"\n📋 总结:")
    print(f"  ⏱️  总完成时间: {makespan_s:.2f}s")
    print(f"  🔄 并发任务对数: {len(concurrent_pairs)}")
    print(f"  ⚡ 总并发时间: {total_concurrent_time:.1f}s")
    print(f"  📊 并发效率: {(total_concurrent_time/makespan_s)*100:.1f}%" if makespan_s > 0 else "  📊 并发效率: N/A")
    
    return {
        'makespan': makespan_s,
        'concurrent_pairs': len(concurrent_pairs),
        'total_concurrent_time': total_concurrent_time,
        'utilization': schedule_result.get('averageUtilization', 0),
        'nodes_used': len(nodes)
    }

def main():
    print("🚀 HEFT vs PPCFT 甘特图结果对比分析")
    print("="*80)
    
    # 分析HEFT
    heft_stats = analyze_gantt_chart("heft_final_result.json", "HEFT")
    
    # 分析PPCFT  
    ppcft_stats = analyze_gantt_chart("ppcft_final_result.json", "PPCFT")
    
    # 对比总结
    print(f"\n{'='*80}")
    print(f"🏆 算法对比总结")
    print(f"{'='*80}")
    
    print(f"\n📊 性能指标对比:")
    print(f"  算法        | Makespan  | 并发对数 | 并发时间 | 利用率   | 节点数")
    print(f"  ------------|-----------|----------|----------|----------|--------")
    print(f"  HEFT        | {heft_stats['makespan']:8.2f}s | {heft_stats['concurrent_pairs']:8d} | {heft_stats['total_concurrent_time']:7.1f}s | {heft_stats['utilization']:8.4f} | {heft_stats['nodes_used']:6d}")
    print(f"  PPCFT       | {ppcft_stats['makespan']:8.2f}s | {ppcft_stats['concurrent_pairs']:8d} | {ppcft_stats['total_concurrent_time']:7.1f}s | {ppcft_stats['utilization']:8.4f} | {ppcft_stats['nodes_used']:6d}")
    
    # 计算改进
    if heft_stats['makespan'] > 0:
        makespan_improvement = ((heft_stats['makespan'] - ppcft_stats['makespan']) / heft_stats['makespan']) * 100
        print(f"\n🎯 性能改进:")
        if makespan_improvement > 0:
            print(f"  ✅ PPCFT makespan 提升: {makespan_improvement:.1f}%")
        else:
            print(f"  ❌ PPCFT makespan 下降: {abs(makespan_improvement):.1f}%")
    
    concurrent_diff = ppcft_stats['concurrent_pairs'] - heft_stats['concurrent_pairs']
    if concurrent_diff > 0:
        print(f"  ✅ PPCFT 并发度提升: +{concurrent_diff} 对")
    elif concurrent_diff < 0:
        print(f"  ❌ PPCFT 并发度下降: {concurrent_diff} 对")
    else:
        print(f"  ➖ 并发度相同")
    
    utilization_diff = ppcft_stats['utilization'] - heft_stats['utilization']
    if utilization_diff > 0:
        print(f"  ✅ PPCFT 利用率提升: +{utilization_diff:.4f}")
    elif utilization_diff < 0:
        print(f"  ❌ PPCFT 利用率下降: {utilization_diff:.4f}")
    else:
        print(f"  ➖ 利用率相同")

if __name__ == "__main__":
    main()
