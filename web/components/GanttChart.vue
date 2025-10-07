<template>
  <div class="gantt-chart">
    <v-card>
      <v-card-title>
        <v-icon left>mdi-chart-gantt</v-icon>
        调度甘特图
        <v-spacer></v-spacer>
        <v-btn icon small @click="exportGanttData">
          <v-icon>mdi-download</v-icon>
        </v-btn>
      </v-card-title>
      
      <v-card-text>
        <!-- 甘特图摘要 -->
        <v-row class="mb-4">
          <v-col cols="12">
            <v-card outlined>
              <v-card-text>
                <v-row>
                  <v-col cols="6" sm="3">
                    <div class="text-center">
                      <div class="text-h6">{{ ganttData.summary.totalTasks }}</div>
                      <div class="text-caption">总任务数</div>
                    </div>
                  </v-col>
                  <v-col cols="6" sm="3">
                    <div class="text-center">
                      <div class="text-h6">{{ ganttData.summary.totalNodes }}</div>
                      <div class="text-caption">节点数</div>
                    </div>
                  </v-col>
                  <v-col cols="6" sm="3">
                    <div class="text-center">
                      <div class="text-h6">{{ formatDuration(ganttData.summary.makespan) }}</div>
                      <div class="text-caption">总耗时</div>
                    </div>
                  </v-col>
                  <v-col cols="6" sm="3">
                    <div class="text-center">
                      <div class="text-h6">{{ ganttData.summary.parallelismDegree.toFixed(1) }}</div>
                      <div class="text-caption">平均并行度</div>
                    </div>
                  </v-col>
                </v-row>
              </v-card-text>
            </v-card>
          </v-col>
        </v-row>

        <!-- 时间轴 -->
        <div class="timeline-header mb-2">
          <v-row no-gutters>
            <v-col cols="2" class="text-center font-weight-bold">节点</v-col>
            <v-col cols="10">
              <div class="time-axis">
                <div 
                  v-for="(slot, index) in ganttData.timeline" 
                  :key="`time-${index}`"
                  class="time-slot-header"
                  :style="{ width: getTimeSlotWidth(slot) + '%' }"
                  :title="getTimeSlotTooltip(slot, index)"
                >
                  {{ formatTimeSlotLabel(slot, index) }}
                </div>
              </div>
            </v-col>
          </v-row>
        </div>

        <!-- 甘特图主体 -->
        <div class="gantt-body">
          <div 
            v-for="node in ganttData.nodes" 
            :key="node.nodeId"
            class="gantt-row"
          >
            <v-row no-gutters class="align-center">
              <!-- 节点信息 -->
              <v-col cols="2" class="node-info pa-2">
                <div class="font-weight-bold">{{ node.nodeId }}</div>
                <div class="text-caption">
                  CPU: {{ ((node.cpuAllocated / node.cpuCapacity) * 100).toFixed(1) }}%
                </div>
                <div class="text-caption">
                  内存: {{ ((node.memoryAllocated / node.memoryCapacity) * 100).toFixed(1) }}%
                </div>
              </v-col>
              
              <!-- 任务时间条 -->
              <v-col cols="10" class="task-timeline">
                <div class="timeline-container" ref="timelineContainer">
                  <!-- 测试：显示所有任务信息 -->
                  <div style="position: absolute; top: -20px; left: 0; font-size: 10px; color: red; z-index: 1000;">
                    任务数量: {{ node.scheduledTasks.length }}, 
                    任务ID: {{ node.scheduledTasks.map(t => `${t.taskId}(${typeof t.taskId})`).join(',') }}
                  </div>
                  
                  <div 
                    v-for="(task, index) in node.scheduledTasks" 
                    :key="`${task.taskId}-${index}`"
                    class="task-bar-simple"
                    :style="getSimpleTaskStyle(task, index, node.scheduledTasks.length)"
                    @click="selectTask(task)"
                    style="opacity: 1 !important; visibility: visible !important;"
                  >
                    <div class="task-content-simple" style="color: white !important; font-weight: bold !important;">
                      <strong style="font-size: 16px !important;">
                        {{ task.taskId !== undefined && task.taskId !== null ? task.taskId : '?' }}
                      </strong>
                      <br>
                      <small style="font-size: 12px !important;">{{ formatTime(task.startTime) }}</small>
                    </div>
                  </div>
                </div>
              </v-col>
            </v-row>
          </div>
        </div>

        <!-- 选中任务详情 -->
        <v-dialog v-model="showTaskDetails" max-width="500">
          <v-card v-if="selectedTask">
            <v-card-title>
              <v-icon left>mdi-information</v-icon>
              任务详情 - {{ selectedTask.taskId }}
              <v-spacer></v-spacer>
              <v-btn icon @click="showTaskDetails = false">
                <v-icon>mdi-close</v-icon>
              </v-btn>
            </v-card-title>
            <v-card-text>
              <v-simple-table dense>
                <tbody>
                  <tr>
                    <td><strong>任务ID</strong></td>
                    <td>{{ selectedTask.taskId }}</td>
                  </tr>
                  <tr>
                    <td><strong>开始时间</strong></td>
                    <td>{{ formatTime(selectedTask.startTime) }}</td>
                  </tr>
                  <tr>
                    <td><strong>结束时间</strong></td>
                    <td>{{ formatTime(selectedTask.endTime) }}</td>
                  </tr>
                  <tr>
                    <td><strong>执行时长</strong></td>
                    <td>{{ formatDuration(selectedTask.duration) }}</td>
                  </tr>
                  <tr>
                    <td><strong>是否关键路径</strong></td>
                    <td>
                      <v-chip 
                        small 
                        :color="isCriticalPath(selectedTask.taskId) ? 'red' : 'grey'"
                        dark
                      >
                        {{ isCriticalPath(selectedTask.taskId) ? '是' : '否' }}
                      </v-chip>
                    </td>
                  </tr>
                </tbody>
              </v-simple-table>
            </v-card-text>
          </v-card>
        </v-dialog>

        <!-- 图例 -->
        <v-row class="mt-4">
          <v-col cols="12">
            <v-card outlined>
              <v-card-subtitle>图例</v-card-subtitle>
              <v-card-text>
                <v-row>
                  <v-col cols="6" sm="3">
                    <div class="legend-item">
                      <div class="legend-color task-bar task-running"></div>
                      <span>正在执行</span>
                    </div>
                  </v-col>
                  <v-col cols="6" sm="3">
                    <div class="legend-item">
                      <div class="legend-color task-bar task-completed"></div>
                      <span>已完成</span>
                    </div>
                  </v-col>
                  <v-col cols="6" sm="3">
                    <div class="legend-item">
                      <div class="legend-color task-bar critical-path"></div>
                      <span>关键路径</span>
                    </div>
                  </v-col>
                  <v-col cols="6" sm="3">
                    <div class="legend-item">
                      <div class="legend-color task-bar"></div>
                      <span>普通任务</span>
                    </div>
                  </v-col>
                </v-row>
              </v-card-text>
            </v-card>
          </v-col>
        </v-row>
      </v-card-text>
    </v-card>
  </div>
</template>

<script lang="ts">
import Vue, { PropType } from 'vue'

// @ts-ignore
declare module 'vue/types/vue' {
  interface Vue {
    ganttData: GanttChartData
    showTaskDetails: boolean
    selectedTask: ScheduledTask | null
  }
}

interface ScheduledTask {
  taskId: string
  taskName: string
  nodeName: string
  startTime: string
  endTime: string
  duration: number
}

interface NodeInfo {
  nodeId: string
  computePower: number
  networkLatency: number
  cpuCapacity: number
  memoryCapacity: number
  cpuAllocated: number
  memoryAllocated: number
  scheduledTasks: ScheduledTask[]
}

interface TimeSlotTask {
  taskId: number
  taskName: string
  nodeName: string
  cpuUsage: number
  memoryUsage: number
  gpuUsage: number
  status: string
}

interface TimeSlot {
  startTime: string
  endTime: string
  duration: number
  tasks: TimeSlotTask[]
}

interface SchedulingSummary {
  totalTasks: number
  totalNodes: number
  makespan: number
  averageUtilization: number
  criticalPathLength: number
  parallelismDegree: number
}

interface GanttChartData {
  timeline: TimeSlot[]
  nodes: NodeInfo[]
  summary: SchedulingSummary
  criticalPath: string[]
}

interface ScheduleResult {
  algorithm: string
  makespan: number
  averageUtilization: number
  criticalPath: string[]
  tasks: Array<{
    taskId: string
    taskName: string
    nodeName: string
    startTime: string
    endTime: string
    duration: number
    cpuRequest: number
    memoryRequest: number
    isInCriticalPath: boolean
  }>
}

export default Vue.extend({
  name: 'GanttChart',
  props: {
    scheduleResult: {
      type: Object as PropType<ScheduleResult>,
      required: true
    },
    nodes: {
      type: Array as PropType<Array<{
        nodeId: string
        computePower: number
        networkLatency: number
        cpuCapacity: number
        memoryCapacity: number
      }>>,
      required: true
    },
    taskInfoList: {
      type: Array as PropType<Array<{
        taskId: number
        taskName: string
        memoryRequirement: number
        cpuRequirement: number
        gpuRequirement: number
        computationCost: number
        dockerImage: string
        dependencies: number[]
      }>>,
      default: () => []
    }
  },
  data() {
    return {
      showTaskDetails: false,
      selectedTask: null as ScheduledTask | null,
      ganttData: {
        timeline: [],
        nodes: [],
        summary: {
          totalTasks: 0,
          totalNodes: 0,
          makespan: 0,
          averageUtilization: 0,
          criticalPathLength: 0,
          parallelismDegree: 0
        },
        criticalPath: []
      } as GanttChartData
    }
  },
  watch: {
    scheduleResult: {
      handler() {
        this.generateGanttData()
      },
      immediate: true,
      deep: true
    },
    nodes: {
      handler() {
        this.generateGanttData()
      },
      deep: true
    }
  },
  methods: {
    generateGanttData() {
      if (!this.scheduleResult || !this.nodes) return

      // 生成时间轴
      const timeline = this.generateTimeline()
      
      // 生成节点信息
      const nodeInfos = this.generateNodeInfos()
      
      // 生成调度摘要
      const summary = this.generateSummary()

      this.ganttData = {
        timeline,
        nodes: nodeInfos,
        summary,
        criticalPath: this.scheduleResult?.criticalPath || []
      }
    },

    generateTimeline(): TimeSlot[] {
      const tasks = this.scheduleResult?.tasks
      if (!tasks || tasks.length === 0) return []

      // 收集所有时间点
      const timePoints = new Set<string>()
      tasks.forEach((task: any) => {
        timePoints.add(task.startTime)
        timePoints.add(task.endTime)
      })

      // 排序时间点
      const sortedTimes = Array.from(timePoints).sort((a, b) => 
        new Date(a).getTime() - new Date(b).getTime()
      )

      // 生成时间片
      const timeline: TimeSlot[] = []
      for (let i = 0; i < sortedTimes.length - 1; i++) {
        const startTime = sortedTimes[i]
        const endTime = sortedTimes[i + 1]
        const duration = new Date(endTime).getTime() - new Date(startTime).getTime()

        // 找到在这个时间片内运行的任务
        const slotTasks: TimeSlotTask[] = []
        tasks.forEach((task: any) => {
          const taskStart = new Date(task.startTime).getTime()
          const taskEnd = new Date(task.endTime).getTime()
          const slotStart = new Date(startTime).getTime()
          const slotEnd = new Date(endTime).getTime()
          
          // 检查任务是否在这个时间片内运行
          if (taskStart <= slotStart && taskEnd >= slotEnd) {
            slotTasks.push({
              taskId: task.taskId,
              taskName: task.taskName || `Task ${task.taskId}`,
              nodeName: task.nodeName || '',
              cpuUsage: task.cpuRequest || task.cpuUsage || 0,
              memoryUsage: task.memoryRequest || task.memoryUsage || 0,
              gpuUsage: task.gpuRequest || task.gpuUsage || 0,
              status: 'running'
            })
          }
        })

        timeline.push({
          startTime,
          endTime,
          duration,
          tasks: slotTasks
        })
      }

      return timeline
    },

    generateNodeInfos(): NodeInfo[] {
      if (!this.nodes || !this.scheduleResult?.tasks) return []

      return this.nodes.map((node: any) => {
        // 找到在该节点上执行的原始任务数据
        const rawNodeTasks = this.scheduleResult!.tasks.filter((task: any) => task.nodeName === node.nodeId)
        
        // 格式化任务数据用于显示
        const nodeTasks = rawNodeTasks.map((task: any) => ({
          taskId: task.taskId,
          taskName: task.taskName || `Task_${task.taskId}`,
          nodeName: task.nodeName,
          startTime: task.startTime,
          endTime: task.endTime,
          duration: task.duration
        }))

        // 计算峰值资源使用（考虑时间重叠）
        let maxCPUUsed = 0
        let maxMemoryUsed = 0
        
        // 找到所有时间点
        const timePoints = new Set<number>()
        rawNodeTasks.forEach((task: any) => {
          timePoints.add(new Date(task.startTime).getTime())
          timePoints.add(new Date(task.endTime).getTime())
        })
        
        // 计算每个时间点的资源使用峰值
        Array.from(timePoints).forEach(timePoint => {
          let cpuAtTime = 0
          let memoryAtTime = 0
          
          rawNodeTasks.forEach((task: any) => {
            const taskStart = new Date(task.startTime).getTime()
            const taskEnd = new Date(task.endTime).getTime()
            
            if (timePoint >= taskStart && timePoint < taskEnd) {
              // 从taskInfoList获取任务的实际资源需求
              const taskInfo = this.taskInfoList.find((t: any) => t.taskId === parseInt(task.taskId))
              if (taskInfo) {
                cpuAtTime += taskInfo.cpuRequirement || 0
                memoryAtTime += taskInfo.memoryRequirement || 0
              } else {
                cpuAtTime += task.cpuRequest || 0
                memoryAtTime += task.memoryRequest || 0
              }
            }
          })
          
          maxCPUUsed = Math.max(maxCPUUsed, cpuAtTime)
          maxMemoryUsed = Math.max(maxMemoryUsed, memoryAtTime)
        })

        return {
          nodeId: node.nodeId,
          computePower: node.computePower,
          networkLatency: node.networkLatency,
          cpuCapacity: node.cpuCapacity,
          memoryCapacity: node.memoryCapacity,
          cpuAllocated: maxCPUUsed,
          memoryAllocated: maxMemoryUsed,
          scheduledTasks: nodeTasks
        }
      })
    },

    generateSummary(): SchedulingSummary {
      const parallelismDegree = this.calculateParallelismDegree()

      return {
        totalTasks: this.scheduleResult?.tasks.length || 0,
        totalNodes: this.nodes?.length || 0,
        makespan: this.scheduleResult?.makespan || 0,
        averageUtilization: this.scheduleResult?.averageUtilization || 0,
        criticalPathLength: this.scheduleResult?.criticalPath.length || 0,
        parallelismDegree
      }
    },

    calculateParallelismDegree(): number {
      const tasks = this.scheduleResult?.tasks
      if (!tasks || tasks.length === 0) return 0

      // 收集所有时间点
      const timePoints = new Set<string>()
      tasks.forEach((task: any) => {
        timePoints.add(task.startTime)
        timePoints.add(task.endTime)
      })

      const sortedTimes = Array.from(timePoints).sort((a, b) => 
        new Date(a).getTime() - new Date(b).getTime()
      )

      // 计算每个时间片的并行任务数
      let totalParallelism = 0
      const totalTimeSlots = sortedTimes.length - 1

      for (let i = 0; i < sortedTimes.length - 1; i++) {
        const startTime = new Date(sortedTimes[i])
        const endTime = new Date(sortedTimes[i + 1])

        let parallelTasks = 0
        for (const task of tasks) {
          const taskStart = new Date(task.startTime)
          const taskEnd = new Date(task.endTime)
          
          if (taskStart <= startTime && taskEnd >= endTime) {
            parallelTasks++
          }
        }

        totalParallelism += parallelTasks
      }

      return totalTimeSlots === 0 ? 0 : totalParallelism / totalTimeSlots
    },

    getTimeSlotWidth(slot: TimeSlot): number {
      if (!this.ganttData.timeline.length) return 0
      
      const totalDuration = this.ganttData.timeline.reduce((sum: number, s: any) => sum + s.duration, 0)
      if (totalDuration === 0) return 100 / this.ganttData.timeline.length // 平均分配
      
      // 确保最小宽度，避免时间片过窄
      const minWidth = 2 // 最小2%宽度
      const calculatedWidth = (slot.duration / totalDuration) * 100
      return Math.max(calculatedWidth, minWidth)
    },

    getTaskBarStyle(task: ScheduledTask) {
      if (!this.ganttData.timeline.length) return {}

      const taskStart = new Date(task.startTime).getTime()
      const taskEnd = new Date(task.endTime).getTime()
      const timelineStart = new Date(this.ganttData.timeline[0].startTime).getTime()
      const timelineEnd = new Date(this.ganttData.timeline[this.ganttData.timeline.length - 1].endTime).getTime()
      
      const totalDuration = timelineEnd - timelineStart
      const startPercent = ((taskStart - timelineStart) / totalDuration) * 100
      const widthPercent = ((taskEnd - taskStart) / totalDuration) * 100

      // 获取任务所在节点的信息
      const nodeInfo = this.ganttData.nodes.find(n => n.nodeId === task.nodeName)
      if (!nodeInfo) {
        return {
          left: `${startPercent}%`,
          width: `${widthPercent}%`,
          position: 'absolute',
          top: '2px',
          height: 'calc(100% - 4px)'
        }
      }

      // 计算任务在节点中的垂直位置和高度（避免重叠，按内存比例显示）
      const { topPercent, heightPercent } = this.calculateTaskPosition(task, nodeInfo)

      // 临时调试：强制不同任务使用不同的垂直位置
      const debugTop = (parseInt(task.taskId) % 4) * 20 + 5 // 每个任务间隔20%
      const debugHeight = 15 // 固定高度15%
      
      console.log(`[DEBUG] 任务${task.taskId} - 计算位置: ${topPercent}%, 调试位置: ${debugTop}%`)

      return {
        left: `${startPercent}%`,
        width: `${widthPercent}%`,
        position: 'absolute',
        top: `${debugTop}%`, // 临时使用调试位置
        height: `${debugHeight}%`, // 临时使用固定高度
        zIndex: 10 + parseInt(task.taskId) // 确保不同z-index
      }
    },

    // 简单的任务样式方法 - 修复垂直分层
    getSimpleTaskStyle(task: any, index: number, totalTasks: number) {
      console.log(`[DEBUG] getSimpleTaskStyle - 任务${task.taskId}, index=${index}, total=${totalTasks}`)
      
      const taskStart = new Date(task.startTime).getTime()
      const taskEnd = new Date(task.endTime).getTime()
      
      // 找到所有任务的时间范围
      const allTasks = this.ganttData.nodes.flatMap(n => n.scheduledTasks)
      const timelineStart = Math.min(...allTasks.map(t => new Date(t.startTime).getTime()))
      const timelineEnd = Math.max(...allTasks.map(t => new Date(t.endTime).getTime()))
      const totalDuration = timelineEnd - timelineStart
      
      // 正确的时间轴位置计算
      const startPercent = totalDuration > 0 ? ((taskStart - timelineStart) / totalDuration) * 80 + 5 : 5
      const widthPercent = totalDuration > 0 ? ((taskEnd - taskStart) / totalDuration) * 80 : 10
      
      // 找到当前节点的所有任务
      const currentNode = this.ganttData.nodes.find(n => n.scheduledTasks.some(t => t.taskId === task.taskId))
      const nodeTasks = currentNode ? currentNode.scheduledTasks : []
      
      // 获取任务内存需求
      const getTaskMemory = (taskId: any) => {
        const taskInfo = this.taskInfoList?.find((t: any) => t.taskId === parseInt(taskId))
        return taskInfo ? taskInfo.memoryRequirement : 256
      }
      
      // 获取节点总内存
      const nodeMemory = currentNode ? (currentNode.memoryCapacity || 2048) : 2048
      
      // 按内存大小排序所有任务，然后分配垂直空间
      const sortedTasks = [...nodeTasks].sort((a, b) => {
        const aMemory = getTaskMemory(a.taskId)
        const bMemory = getTaskMemory(b.taskId)
        return aMemory - bMemory // 从小到大排序
      })
      
      // 计算当前任务的垂直位置
      const taskIndex = sortedTasks.findIndex(t => t.taskId === task.taskId)
      const currentTaskMemory = getTaskMemory(task.taskId)
      
      // 基于内存比例计算高度（最小20%，最大80%）
      const memoryPercent = Math.max(Math.min((currentTaskMemory / nodeMemory) * 100, 80), 20)
      
      // 计算累积的垂直位置
      let accumulatedTop = 5 // 5%上边距
      for (let i = 0; i < taskIndex; i++) {
        const prevTaskMemory = getTaskMemory(sortedTasks[i].taskId)
        const prevHeight = Math.max(Math.min((prevTaskMemory / nodeMemory) * 100, 80), 20)
        accumulatedTop += prevHeight + 2 // 2%间距
      }
      
      // 确保不超出容器范围
      const maxTop = 90 - memoryPercent
      const finalTop = Math.min(accumulatedTop, maxTop)
      
      console.log(`[DEBUG] 任务${task.taskId} - 内存: ${currentTaskMemory}MB/${nodeMemory}MB (${memoryPercent.toFixed(1)}%)`)
      console.log(`[DEBUG] 任务${task.taskId} - 排序位置: ${taskIndex}/${sortedTasks.length}`)
      console.log(`[DEBUG] 任务${task.taskId} - 垂直位置: top=${finalTop.toFixed(1)}%, height=${memoryPercent.toFixed(1)}%`)
      
      // 根据任务ID分配颜色
      const colors = ['#4CAF50', '#2196F3', '#FF9800', '#9C27B0', '#F44336', '#795548', '#607D8B', '#E91E63', '#3F51B5', '#009688']
      const bgColor = colors[parseInt(task.taskId) % colors.length]
      
      return {
        position: 'absolute',
        left: `${startPercent}%`,
        top: `${finalTop}%`,
        width: `${Math.max(widthPercent, 8)}%`, // 最小宽度8%
        height: `${memoryPercent}%`,
        backgroundColor: bgColor,
        border: '3px solid #ffffff',
        borderRadius: '6px',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        color: '#ffffff',
        fontSize: '14px',
        fontWeight: 'bold',
        textShadow: '1px 1px 2px rgba(0,0,0,0.5)',
        zIndex: 100 + parseInt(task.taskId),
        opacity: '1',
        minHeight: '30px',
        boxShadow: '0 3px 10px rgba(0,0,0,0.4)',
        cursor: 'pointer'
      }
    },

    // 获取任务的内存使用量
    getTaskMemoryUsage(task: ScheduledTask): number {
      // 从任务信息中获取内存需求
      const taskInfo = this.taskInfoList.find((t: any) => t.taskId === parseInt(task.taskId))
      return taskInfo ? taskInfo.memoryRequirement : 512 // 默认512MB
    },

    // 计算任务在节点中的垂直位置，避免重叠，按内存比例显示
    calculateTaskPosition(task: ScheduledTask, nodeInfo: any) {
      const taskStart = new Date(task.startTime).getTime()
      const taskEnd = new Date(task.endTime).getTime()
      
      console.log(`[DEBUG] 计算任务${task.taskId}位置, 时间: ${task.startTime} - ${task.endTime}`)
      
      // 找到与当前任务时间重叠的所有任务
      const overlappingTasks = nodeInfo.scheduledTasks.filter((t: any) => {
        const tStart = new Date(t.startTime).getTime()
        const tEnd = new Date(t.endTime).getTime()
        // 检查时间是否有重叠
        const hasOverlap = !(tEnd <= taskStart || tStart >= taskEnd)
        if (hasOverlap) {
          console.log(`[DEBUG] 任务${task.taskId}与任务${t.taskId}时间重叠`)
        }
        return hasOverlap
      }).sort((a: any, b: any) => {
        // 按开始时间排序，如果开始时间相同则按taskId排序
        const timeCompare = new Date(a.startTime).getTime() - new Date(b.startTime).getTime()
        return timeCompare !== 0 ? timeCompare : parseInt(a.taskId) - parseInt(b.taskId)
      })
      
      console.log(`[DEBUG] 任务${task.taskId}的重叠任务:`, overlappingTasks.map((t: any) => t.taskId))

      const totalMemory = nodeInfo.memoryCapacity
      const currentTaskMemory = this.getTaskMemoryUsage(task)
      
      // 计算当前任务的内存占比（至少15%，最多80%）
      const memoryPercent = Math.max(Math.min((currentTaskMemory / totalMemory) * 100, 80), 15)
      
      // 找到当前任务在重叠任务列表中的位置
      const taskIndex = overlappingTasks.findIndex((t: any) => t.taskId === task.taskId)
      
      if (taskIndex === -1) {
        // 如果没找到，返回默认位置
        return {
          topPercent: 5, // 留5%的上边距
          heightPercent: memoryPercent
        }
      }
      
      // 计算垂直位置：平均分配可用空间，但保持内存比例的相对大小
      const totalTasks = overlappingTasks.length
      const availableHeight = 90 // 使用90%的高度，留10%作为边距
      
      if (totalTasks === 1) {
        // 单独任务，居中显示
        const topMargin = (100 - memoryPercent) / 2
        return {
          topPercent: topMargin,
          heightPercent: memoryPercent
        }
      }
      
      // 多个任务：按内存比例分配空间，但确保不重叠
      let accumulatedTop = 5 // 5%上边距
      
      for (let i = 0; i < taskIndex; i++) {
        const prevTaskMemory = this.getTaskMemoryUsage(overlappingTasks[i])
        const prevMemoryPercent = Math.max(Math.min((prevTaskMemory / totalMemory) * 100, 80), 15)
        accumulatedTop += prevMemoryPercent + 2 // 2%间距
      }
      
      // 确保不会超出容器
      const maxTop = 95 - memoryPercent
      const finalTop = Math.min(accumulatedTop, maxTop)
      
      console.log(`[DEBUG] 任务${task.taskId}最终位置: top=${finalTop}%, height=${memoryPercent}%`)
      
      return {
        topPercent: finalTop,
        heightPercent: memoryPercent
      }
    },

    isCriticalPath(taskId: string): boolean {
      return this.ganttData.criticalPath.includes(taskId)
    },

    isRunning(task: ScheduledTask): boolean {
      const now = new Date()
      const taskStart = new Date(task.startTime)
      const taskEnd = new Date(task.endTime)
      return now >= taskStart && now <= taskEnd
    },

    isCompleted(task: ScheduledTask): boolean {
      const now = new Date()
      const taskEnd = new Date(task.endTime)
      return now > taskEnd
    },

    selectTask(task: ScheduledTask) {
      this.selectedTask = task
      this.showTaskDetails = true
    },

    formatTime(timeStr: string): string {
      return new Date(timeStr).toLocaleTimeString('zh-CN', {
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit'
      })
    },

    formatTimeSlotLabel(slot: TimeSlot, index: number): string {
      const time = this.formatTime(slot.startTime)
      
      // 检查是否有相同的时间标签
      const sameTimeCount = this.ganttData.timeline.slice(0, index).filter(s => 
        this.formatTime(s.startTime) === time
      ).length
      
      if (sameTimeCount > 0) {
        return `${time} (${sameTimeCount + 1})`
      }
      
      return time
    },

    getTimeSlotTooltip(slot: TimeSlot, index: number): string {
      const startTime = this.formatTime(slot.startTime)
      const endTime = this.formatTime(slot.endTime)
      const duration = this.formatDuration(slot.duration)
      const taskCount = slot.tasks ? slot.tasks.length : 0
      
      return `时间段: ${startTime} - ${endTime}\n持续时间: ${duration}\n并发任务: ${taskCount}个`
    },

    formatDuration(nanoseconds: number): string {
      const seconds = nanoseconds / 1000000000
      if (seconds < 60) {
        return `${seconds.toFixed(1)}s`
      } else if (seconds < 3600) {
        return `${(seconds / 60).toFixed(1)}min`
      } else {
        return `${(seconds / 3600).toFixed(1)}h`
      }
    },

    exportGanttData() {
      const data = {
        ganttData: this.ganttData,
        scheduleResult: this.scheduleResult,
        exportTime: new Date().toISOString()
      }

      const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' })
      const url = window.URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `gantt_chart_${new Date().getTime()}.json`
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      window.URL.revokeObjectURL(url)
    }
  }
})
</script>

<style scoped>
.gantt-chart {
  width: 100%;
  overflow-x: auto;
}

.timeline-header {
  border-bottom: 2px solid #e0e0e0;
}

.time-axis {
  display: flex;
  border-bottom: 1px solid #ccc;
}

.time-slot-header {
  border-right: 1px solid #ddd;
  padding: 4px;
  font-size: 12px;
  text-align: center;
  background-color: #f5f5f5;
}

.gantt-body {
  min-height: 300px;
}

.gantt-row {
  border-bottom: 1px solid #e0e0e0;
  min-height: 200px; /* 大幅增加高度以更好显示任务比例 */
}

.node-info {
  border-right: 2px solid #e0e0e0;
  background-color: #fafafa;
  min-height: 200px; /* 增加高度 */
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.task-timeline {
  position: relative;
  min-height: 200px; /* 大幅增加高度 */
  padding: 8px 0; /* 增加padding提供更多垂直空间 */
}

.timeline-container {
  position: relative;
  height: 100%;
  width: 100%;
}

.task-bar {
  background: linear-gradient(135deg, #42a5f5 0%, #1e88e5 100%);
  border: 3px solid #1565c0;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.3s ease;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: white;
  font-size: 12px;
  font-weight: bold;
  box-shadow: 0 4px 12px rgba(0,0,0,0.25);
  overflow: hidden;
  position: relative;
  min-height: 30px; /* 确保最小高度 */
}

.task-bar:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 8px rgba(0,0,0,0.2);
}

.task-bar.critical-path {
  background: linear-gradient(135deg, #ef5350 0%, #d32f2f 100%);
  border-color: #c62828;
}

.task-bar.task-running {
  background: linear-gradient(135deg, #66bb6a 0%, #43a047 100%);
  border-color: #2e7d32;
  animation: pulse 2s infinite;
}

.task-bar.task-completed {
  background: linear-gradient(135deg, #90a4ae 0%, #607d8b 100%);
  border-color: #455a64;
}

@keyframes pulse {
  0% { opacity: 1; }
  50% { opacity: 0.7; }
  100% { opacity: 1; }
}

.task-content {
  text-align: center;
  padding: 2px;
  overflow: hidden;
}

.task-bar-simple {
  cursor: pointer !important;
  transition: all 0.3s ease !important;
  opacity: 1 !important;
  visibility: visible !important;
}

.task-bar-simple:hover {
  transform: scale(1.05) !important;
  box-shadow: 0 4px 8px rgba(0,0,0,0.3) !important;
}

.task-content-simple {
  text-align: center;
  line-height: 1.2;
  overflow: hidden;
}

.task-id {
  display: block;
  font-weight: bold;
}

.task-details {
  font-size: 10px;
  opacity: 0.9;
}

.legend-item {
  display: flex;
  align-items: center;
  margin-bottom: 8px;
}

.legend-color {
  width: 20px;
  height: 12px;
  margin-right: 8px;
  border-radius: 2px;
}
</style>
