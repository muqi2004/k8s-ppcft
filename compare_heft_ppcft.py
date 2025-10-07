#!/usr/bin/env python3
import json
from datetime import datetime

def parse_time(time_str):
    """解析时间字符串为datetime对象"""
    # 处理纳秒精度的时间戳，截取到微秒
    if '.' in time_str:
        base_time, fraction_and_z = time_str.split('.')
        fraction = fraction_and_z.rstrip('Z')
        # 截取到6位微秒
        if len(fraction) > 6:
            fraction = fraction[:6]
        time_str = f"{base_time}.{fraction}Z"
    return datetime.strptime(time_str, "%Y-%m-%dT%H:%M:%S.%fZ")

def analyze_concurrency(tasks):
    """分析任务的并发执行情况"""
    # 按节点分组
    nodes = {}
    for task in tasks:
        node = task['nodeName']
        if node not in nodes:
            nodes[node] = []
        nodes[node].append({
            'taskId': task['taskId'],
            'startTime': parse_time(task['startTime']),
            'endTime': parse_time(task['endTime']),
            'cpuUsage': task['cpuUsage'],
            'memoryUsage': task['memoryUsage'],
            'gpuUsage': task['gpuUsage']
        })
    
    # 检查每个节点的并发情况
    concurrent_pairs = []
    for node, node_tasks in nodes.items():
        for i, task1 in enumerate(node_tasks):
            for j, task2 in enumerate(node_tasks):
                if i < j:  # 避免重复比较
                    # 检查时间重叠
                    overlap_start = max(task1['startTime'], task2['startTime'])
                    overlap_end = min(task1['endTime'], task2['endTime'])
                    if overlap_start < overlap_end:
                        overlap_duration = (overlap_end - overlap_start).total_seconds()
                        concurrent_pairs.append({
                            'node': node,
                            'task1': task1['taskId'],
                            'task2': task2['taskId'],
                            'overlap_duration': overlap_duration,
                            'total_cpu': task1['cpuUsage'] + task2['cpuUsage'],
                            'total_memory': task1['memoryUsage'] + task2['memoryUsage'],
                            'total_gpu': task1['gpuUsage'] + task2['gpuUsage']
                        })
    
    return nodes, concurrent_pairs

def analyze_algorithm(file_path, algorithm_name):
    """分析单个算法的调度结果"""
    with open(file_path, 'r') as f:
        data = json.load(f)
    
    schedule_result = data['scheduleResult']
    tasks = schedule_result['tasks']
    makespan_ns = schedule_result['makespan']
    makespan_s = makespan_ns / 1_000_000_000.0
    
    print(f"\n=== {algorithm_name} 调度结果分析 ===")
    print(f"总完成时间 (Makespan): {makespan_s:.2f}s")
    print(f"任务总数: {len(tasks)}")
    print(f"平均利用率: {schedule_result.get('averageUtilization', 'N/A'):.4f}")
    
    # 分析并发执行
    nodes, concurrent_pairs = analyze_concurrency(tasks)
    
    print(f"\n节点分配情况:")
    for node, node_tasks in nodes.items():
        print(f"  {node}: {len(node_tasks)} 个任务")
        for task in sorted(node_tasks, key=lambda x: x['startTime']):
            duration = (task['endTime'] - task['startTime']).total_seconds()
            print(f"    任务{task['taskId']}: {task['startTime'].strftime('%H:%M:%S.%f')[:-3]} - {task['endTime'].strftime('%H:%M:%S.%f')[:-3]} ({duration:.1f}s)")
    
    print(f"\n并发执行分析:")
    if concurrent_pairs:
        print(f"  发现 {len(concurrent_pairs)} 对并发任务:")
        for pair in concurrent_pairs:
            print(f"    {pair['node']}: 任务{pair['task1']} 和 任务{pair['task2']} 并发 {pair['overlap_duration']:.1f}s")
            print(f"      资源使用: CPU={pair['total_cpu']}, Memory={pair['total_memory']}MB, GPU={pair['total_gpu']}")
    else:
        print(f"  无并发执行")
    
    return makespan_s, len(concurrent_pairs)

def main():
    print("HEFT vs PPCFT 调度结果对比分析")
    print("=" * 50)
    
    # 分析HEFT
    heft_makespan, heft_concurrent = analyze_algorithm("heft_result_final.json", "HEFT")
    
    # 分析PPCFT
    ppcft_makespan, ppcft_concurrent = analyze_algorithm("ppcft_result_final.json", "PPCFT")
    
    # 对比总结
    print(f"\n=== 对比总结 ===")
    print(f"HEFT  - Makespan: {heft_makespan:.2f}s, 并发任务对: {heft_concurrent}")
    print(f"PPCFT - Makespan: {ppcft_makespan:.2f}s, 并发任务对: {ppcft_concurrent}")
    
    if ppcft_makespan < heft_makespan:
        improvement = ((heft_makespan - ppcft_makespan) / heft_makespan) * 100
        print(f"PPCFT 性能提升: {improvement:.1f}%")
    else:
        degradation = ((ppcft_makespan - heft_makespan) / heft_makespan) * 100
        print(f"PPCFT 性能下降: {degradation:.1f}%")
    
    print(f"并发执行对比: HEFT({heft_concurrent}) vs PPCFT({ppcft_concurrent})")

if __name__ == "__main__":
    main()
