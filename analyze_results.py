#!/usr/bin/env python3
import json
import sys

def analyze_schedule(filename, algorithm_name):
    with open(filename, 'r') as f:
        data = json.load(f)
    
    print(f"\n=== {algorithm_name} 调度结果分析 ===")
    
    # 基本信息
    schedule_result = data['scheduleResult']
    tasks = schedule_result['tasks']
    makespan = schedule_result['makespan'] / 1e9  # 转换为秒
    
    print(f"总完成时间 (Makespan): {makespan:.2f}s")
    print(f"任务总数: {len(tasks)}")
    
    # 按节点分组任务
    node_tasks = {}
    for task in tasks:
        node_name = task['nodeName']
        if node_name not in node_tasks:
            node_tasks[node_name] = []
        node_tasks[node_name].append(task)
    
    print(f"\n节点分配情况:")
    for node_name, node_task_list in node_tasks.items():
        print(f"  {node_name}: {len(node_task_list)} 个任务")
        for task in sorted(node_task_list, key=lambda x: x['startTime']):
            start_time = task['startTime'].split('T')[1].replace('Z', '')
            end_time = task['endTime'].split('T')[1].replace('Z', '')
            duration = task['duration'] / 1e9
            print(f"    任务{task['taskId']}: {start_time} - {end_time} ({duration:.2f}s)")
    
    # 检查并发执行
    print(f"\n并发执行分析:")
    for node_name, node_task_list in node_tasks.items():
        print(f"  {node_name}:")
        # 按开始时间排序
        sorted_tasks = sorted(node_task_list, key=lambda x: x['startTime'])
        
        concurrent_periods = []
        for i in range(len(sorted_tasks)):
            for j in range(i+1, len(sorted_tasks)):
                task1 = sorted_tasks[i]
                task2 = sorted_tasks[j]
                
                # 检查时间重叠
                start1 = task1['startTime']
                end1 = task1['endTime']
                start2 = task2['startTime']
                end2 = task2['endTime']
                
                # 如果task2开始时间在task1结束时间之前，说明有重叠
                if start2 < end1:
                    overlap_start = max(start1, start2)
                    overlap_end = min(end1, end2)
                    print(f"    任务{task1['taskId']} 和 任务{task2['taskId']} 并发执行")
                    print(f"      重叠时间: {overlap_start.split('T')[1].replace('Z', '')} - {overlap_end.split('T')[1].replace('Z', '')}")
                    
                    # 检查资源使用
                    total_cpu = task1['cpuUsage'] + task2['cpuUsage']
                    total_memory = task1['memoryUsage'] + task2['memoryUsage']
                    total_gpu = task1['gpuUsage'] + task2['gpuUsage']
                    print(f"      资源使用: CPU={total_cpu}, Memory={total_memory}MB, GPU={total_gpu}")
        
        concurrent_count = len([1 for i, t1 in enumerate(sorted_tasks) for j, t2 in enumerate(sorted_tasks) 
                if i < j and t2['startTime'] < t1['endTime']])
        if concurrent_count == 0:
            print(f"    无并发执行")

if __name__ == "__main__":
    analyze_schedule("heft_result.json", "HEFT")
    analyze_schedule("ppcft_result.json", "PPCFT")
