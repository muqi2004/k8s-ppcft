#!/usr/bin/env python3
import json
from datetime import datetime

def parse_time(time_str):
    """解析时间字符串为datetime对象"""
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

def analyze_heft_fix():
    """分析修复后的HEFT结果"""
    with open('heft_fixed_result.json', 'r') as f:
        data = json.load(f)
    
    schedule_result = data['scheduleResult']
    tasks = schedule_result['tasks']
    makespan_ns = schedule_result['makespan']
    makespan_s = makespan_ns / 1_000_000_000.0
    
    print(f"🔧 修复后的HEFT算法分析")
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
    
    print(f"\n📋 总结:")
    print(f"  ⏱️  总完成时间: {makespan_s:.2f}s")
    print(f"  🔄 并发任务对数: {len(concurrent_pairs)}")
    print(f"  ⚡ 总并发时间: {total_concurrent_time:.1f}s")
    print(f"  📊 并发效率: {(total_concurrent_time/makespan_s)*100:.1f}%" if makespan_s > 0 else "  📊 并发效率: N/A")
    
    # 与之前的结果对比
    print(f"\n🏆 修复效果对比:")
    old_makespan = 163.82  # 修复前的结果
    original_makespan = 101.52  # 最初的结果
    
    fix_improvement = ((old_makespan - makespan_s) / old_makespan) * 100
    vs_original = ((original_makespan - makespan_s) / original_makespan) * 100
    
    print(f"  ✅ 相比修复前: makespan从{old_makespan:.2f}s改善到{makespan_s:.2f}s，提升{fix_improvement:.1f}%")
    if abs(vs_original) < 5:
        print(f"  ✅ 相比原始结果: makespan {makespan_s:.2f}s vs {original_makespan:.2f}s，差异{abs(vs_original):.1f}%（基本恢复）")
    else:
        print(f"  ⚠️  相比原始结果: makespan {makespan_s:.2f}s vs {original_makespan:.2f}s，差异{abs(vs_original):.1f}%")

if __name__ == "__main__":
    analyze_heft_fix()
