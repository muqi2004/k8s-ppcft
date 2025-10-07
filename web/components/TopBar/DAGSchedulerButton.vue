<template>
  <div>
    <v-btn
      color="primary"
      outlined
      class="mr-2"
      @click="dialog = true"
    >
      <v-icon left>mdi-graph</v-icon>
      DAG调度器
    </v-btn>

    <v-dialog v-model="dialog" fullscreen hide-overlay transition="dialog-bottom-transition">
      <v-card>
        <v-toolbar dark color="primary">
          <v-btn icon dark @click="dialog = false">
            <v-icon>mdi-close</v-icon>
          </v-btn>
          <v-toolbar-title>DAG任务调度器</v-toolbar-title>
          <v-spacer></v-spacer>
          <v-btn icon @click="showHelp = !showHelp">
            <v-icon>mdi-help-circle</v-icon>
          </v-btn>
        </v-toolbar>

        <v-container fluid>
          <!-- 帮助信息 -->
          <v-expand-transition>
            <v-row v-show="showHelp">
              <v-col cols="12">
                <v-card color="info" dark class="mb-4">
                  <v-card-text>
                    <h3>使用说明</h3>
                    <p>1. <strong>必需文件</strong>：上传依赖关系矩阵（任务间通信量）和性能矩阵（任务计算量、内存需求）</p>
                    <p>2. <strong>可选文件</strong>：上传处理器集群配置文件（JSON/YAML格式），定义节点的计算能力、网络延迟等参数</p>
                    <p>3. 选择调度算法（默认HEFT）</p>
                    <p>4. 点击"开始调度"按钮，系统将清理之前的资源并重新调度</p>
                    <p>5. 查看调度结果和节点分配情况</p>
                    <p><strong>注意</strong>：每次调度前会自动清理之前创建的所有DAG相关Pods和资源</p>
                  </v-card-text>
                </v-card>
              </v-col>
            </v-row>
          </v-expand-transition>

          <v-row>
            <!-- 左侧：文件上传和配置 -->
            <v-col cols="12" md="4">
              <v-card>
                <v-card-title>
                  <v-icon left>mdi-upload</v-icon>
                  文件上传
                </v-card-title>
                <v-card-text>
                  <!-- 依赖矩阵文件 -->
                  <v-file-input
                    v-model="dependencyFile"
                    label="依赖关系矩阵文件"
                    placeholder="选择依赖矩阵文件"
                    prepend-icon="mdi-graph-outline"
                    accept=".txt,.csv,.dat"
                    outlined
                    dense
                    class="mb-3"
                  >
                    <template v-slot:append-outer>
                      <v-btn
                        icon
                        small
                        @click="downloadSampleFile('dependency')"
                        title="下载示例文件"
                      >
                        <v-icon>mdi-download</v-icon>
                      </v-btn>
                    </template>
                  </v-file-input>

                  <!-- 性能矩阵文件 -->
                  <v-file-input
                    v-model="performanceFile"
                    label="任务性能矩阵文件"
                    placeholder="选择性能矩阵文件"
                    prepend-icon="mdi-speedometer"
                    accept=".txt,.csv,.dat"
                    outlined
                    dense
                    class="mb-3"
                  >
                    <template v-slot:append-outer>
                      <v-btn
                        icon
                        small
                        @click="downloadSampleFile('performance')"
                        title="下载示例文件"
                      >
                        <v-icon>mdi-download</v-icon>
                      </v-btn>
                    </template>
                  </v-file-input>

                  <!-- 处理器集群配置文件 -->
                  <v-file-input
                    v-model="clusterConfigFile"
                    label="处理器集群配置文件"
                    placeholder="选择集群配置文件"
                    prepend-icon="mdi-server-network"
                    accept=".json,.yaml,.yml,.txt"
                    outlined
                    dense
                    class="mb-3"
                  >
                    <template v-slot:append-outer>
                      <v-btn
                        icon
                        small
                        @click="downloadSampleFile('cluster')"
                        title="下载示例配置"
                      >
                        <v-icon>mdi-download</v-icon>
                      </v-btn>
                    </template>
                  </v-file-input>

                  <!-- 调度算法选择 -->
                  <v-select
                    v-model="selectedAlgorithm"
                    :items="algorithms"
                    label="调度算法"
                    outlined
                    dense
                    class="mb-3"
                  ></v-select>

                  <!-- 调度按钮 -->
                  <v-btn
                    color="primary"
                    block
                    large
                    :loading="isScheduling"
                    :disabled="!canSchedule"
                    @click="startScheduling"
                  >
                    <v-icon left>mdi-play</v-icon>
                    开始调度
                  </v-btn>
                </v-card-text>
              </v-card>

              <!-- 节点信息 -->
              <v-card class="mt-4">
                <v-card-title>
                  <v-icon left>mdi-server</v-icon>
                  集群节点信息
                  <v-spacer></v-spacer>
                  <v-btn icon small @click="refreshNodes">
                    <v-icon>mdi-refresh</v-icon>
                  </v-btn>
                </v-card-title>
                <v-card-text>
                  <v-simple-table dense>
                    <template v-slot:default>
                      <thead>
                        <tr>
                          <th>节点ID</th>
                          <th>计算能力</th>
                          <th>CPU容量</th>
                          <th>内存容量</th>
                          <th>GPU容量</th>
                        </tr>
                      </thead>
                      <tbody>
                        <tr v-for="node in nodes" :key="node.nodeId">
                          <td>{{ node.nodeId }}</td>
                          <td>
                            <v-chip small :color="getPerformanceColor(node.computePower)">
                              {{ node.computePower.toFixed(1) }}x
                            </v-chip>
                          </td>
                          <td>{{ (node.cpuCapacity / 1000).toFixed(1) }} cores</td>
                          <td>{{ (node.memoryCapacity / 1024).toFixed(1) }} GB</td>
                          <td>
                            <v-chip 
                              small 
                              :color="node.gpuCapacity && node.gpuCapacity > 0 ? 'green' : 'grey'"
                              :outlined="!node.gpuCapacity || node.gpuCapacity === 0"
                            >
                              {{ node.gpuCapacity || 0 }} GPU{{ (node.gpuCapacity || 0) > 1 ? 's' : '' }}
                            </v-chip>
                          </td>
                        </tr>
                      </tbody>
                    </template>
                  </v-simple-table>
                </v-card-text>
              </v-card>
            </v-col>

            <!-- 右侧：调度结果和可视化 -->
            <v-col cols="12" md="8">
              <v-card v-if="scheduleResult">
                <v-card-title>
                  <v-icon left>mdi-chart-gantt</v-icon>
                  调度结果
                  <v-spacer></v-spacer>
                  <v-btn icon small @click="exportResults">
                    <v-icon>mdi-export</v-icon>
                  </v-btn>
                </v-card-title>
                <v-card-text>
                  <!-- 调度摘要 -->
                  <v-row class="mb-4">
                    <v-col cols="6" sm="3">
                      <v-card outlined>
                        <v-card-text class="text-center">
                          <div class="text-h6">{{ scheduleResult.tasks.length }}</div>
                          <div class="text-caption">总任务数</div>
                        </v-card-text>
                      </v-card>
                    </v-col>
                    <v-col cols="6" sm="3">
                      <v-card outlined color="primary" dark>
                        <v-card-text class="text-center">
                          <v-icon size="20" class="mb-1">mdi-clock-outline</v-icon>
                          <div class="text-h5 font-weight-bold">{{ formatDuration(scheduleResult.makespan) }}</div>
                          <div class="text-caption">总完成时间 (Makespan)</div>
                          <div class="text-caption font-weight-light">{{ formatDurationDetailed(scheduleResult.makespan) }}</div>
                        </v-card-text>
                      </v-card>
                    </v-col>
                    <v-col cols="6" sm="3">
                      <v-card outlined>
                        <v-card-text class="text-center">
                          <div class="text-h6">{{ (scheduleResult.averageUtilization * 100).toFixed(1) }}%</div>
                          <div class="text-caption">平均利用率</div>
                        </v-card-text>
                      </v-card>
                    </v-col>
                    <v-col cols="6" sm="3">
                      <v-card outlined>
                        <v-card-text class="text-center">
                          <div class="text-h6">{{ scheduleResult.criticalPath.length }}</div>
                          <div class="text-caption">关键路径长度</div>
                        </v-card-text>
                      </v-card>
                    </v-col>
                  </v-row>

                  <!-- 结果视图切换 -->
                  <v-tabs v-model="resultTab" class="mb-4">
                    <v-tab key="gantt">
                      <v-icon left>mdi-chart-gantt</v-icon>
                      甘特图
                    </v-tab>
                    <v-tab key="table">
                      <v-icon left>mdi-table</v-icon>
                      调度表
                    </v-tab>
                    <v-tab key="tasks">
                      <v-icon left>mdi-format-list-bulleted</v-icon>
                      任务信息
                    </v-tab>
                    <v-tab key="dag">
                      <v-icon left>mdi-graph</v-icon>
                      DAG图
                    </v-tab>
                  </v-tabs>

                  <v-tabs-items v-model="resultTab">
                    <!-- 甘特图视图 -->
                    <v-tab-item key="gantt">
                      <GanttChart 
                        :schedule-result="scheduleResult"
                        :nodes="nodes"
                        :task-info-list="taskInfoList"
                      />
                    </v-tab-item>

                    <!-- 调度表视图 -->
                    <v-tab-item key="table">
                      <v-data-table
                        :headers="scheduleHeaders"
                        :items="scheduleResult.tasks"
                        :items-per-page="10"
                      >
                        <template v-slot:item.taskId="{ item }">
                          <v-chip
                            small
                            :color="isInCriticalPath(item.taskId) ? 'red' : 'primary'"
                            dark
                          >
                            Task {{ item.taskId }}
                          </v-chip>
                        </template>
                        <template v-slot:item.startTime="{ item }">
                          {{ formatTime(item.startTime) }}
                        </template>
                        <template v-slot:item.endTime="{ item }">
                          {{ formatTime(item.endTime) }}
                        </template>
                        <template v-slot:item.duration="{ item }">
                          {{ formatDuration(item.duration) }}
                        </template>
                        <template v-slot:item.priority="{ item }">
                          {{ item.priority.toFixed(2) }}
                        </template>
                      </v-data-table>
                    </v-tab-item>

                    <!-- 任务信息表视图 -->
                    <v-tab-item key="tasks">
                      <v-card outlined>
                        <v-card-title>
                          <v-icon left>mdi-format-list-bulleted</v-icon>
                          任务详细信息
                        </v-card-title>
                        <v-card-text>
                          <v-data-table
                            :headers="taskInfoHeaders"
                            :items="taskInfoList"
                            :items-per-page="10"
                            class="elevation-1"
                          >
                            <template v-slot:item.taskId="{ item }">
                              <v-chip
                                small
                                :color="isInCriticalPath(item.taskId) ? 'red' : 'primary'"
                                dark
                              >
                                Task {{ item.taskId }}
                              </v-chip>
                            </template>
                            <template v-slot:item.cpuRequirement="{ item }">
                              <v-chip small color="blue" outlined>
                                {{ item.cpuRequirement }} mCPU
                              </v-chip>
                            </template>
                            <template v-slot:item.memoryRequirement="{ item }">
                              <v-chip small color="green" outlined>
                                {{ item.memoryRequirement }} MB
                              </v-chip>
                            </template>
                            <template v-slot:item.gpuRequirement="{ item }">
                              <v-chip 
                                small 
                                :color="item.gpuRequirement > 0 ? 'purple' : 'grey'"
                                :outlined="item.gpuRequirement === 0"
                              >
                                {{ item.gpuRequirement }} GPU{{ item.gpuRequirement > 1 ? 's' : '' }}
                              </v-chip>
                            </template>
                            <template v-slot:item.dependencies="{ item }">
                              <div v-if="item.dependencies && item.dependencies.length > 0">
                                <v-chip
                                  v-for="dep in item.dependencies"
                                  :key="dep"
                                  x-small
                                  color="orange"
                                  outlined
                                  class="ma-1"
                                >
                                  Task {{ dep }}
                                </v-chip>
                              </div>
                              <span v-else class="grey--text text-caption">无依赖</span>
                            </template>
                            <template v-slot:item.dockerImage="{ item }">
                              <v-tooltip bottom>
                                <template v-slot:activator="{ on, attrs }">
                                  <v-chip
                                    small
                                    color="teal"
                                    outlined
                                    v-bind="attrs"
                                    v-on="on"
                                  >
                                    <v-icon left small>mdi-docker</v-icon>
                                    {{ getImageShortName(item.dockerImage) }}
                                  </v-chip>
                                </template>
                                <span>{{ item.dockerImage }}</span>
                              </v-tooltip>
                            </template>
                            <template v-slot:item.computationCost="{ item }">
                              {{ item.computationCost.toFixed(1) }}s
                            </template>
                          </v-data-table>
                        </v-card-text>
                      </v-card>
                    </v-tab-item>

                    <!-- DAG依赖关系图视图 -->
                    <v-tab-item key="dag">
                      <v-card outlined>
                        <v-card-title>
                          <v-icon left>mdi-graph</v-icon>
                          任务依赖关系图 (DAG)
                          <v-spacer></v-spacer>
                          <v-btn-toggle v-model="dagLayout" dense>
                            <v-btn small value="TB">
                              <v-icon small>mdi-arrow-down</v-icon>
                              垂直
                            </v-btn>
                            <v-btn small value="LR">
                              <v-icon small>mdi-arrow-right</v-icon>
                              水平
                            </v-btn>
                          </v-btn-toggle>
                        </v-card-title>
                        <v-card-text>
                          <div id="dag-container" style="height: 500px; border: 1px solid #e0e0e0;">
                            <DAGVisualization
                              :tasks="taskInfoList"
                              :layout="dagLayout"
                              :critical-path="scheduleResult ? scheduleResult.criticalPath : []"
                            />
                          </div>
                        </v-card-text>
                      </v-card>
                    </v-tab-item>
                  </v-tabs-items>
                </v-card-text>
              </v-card>

              <!-- 空状态 -->
              <v-card v-else>
                <v-card-text class="text-center py-12">
                  <v-icon size="64" color="grey lighten-1">mdi-graph-outline</v-icon>
                  <div class="text-h6 mt-4 grey--text">还没有调度结果</div>
                  <div class="text-body-2 grey--text">请上传矩阵文件并开始调度</div>
                </v-card-text>
              </v-card>
            </v-col>
          </v-row>
        </v-container>
      </v-card>
    </v-dialog>

    <!-- 错误提示 -->
    <v-snackbar v-model="showError" color="error" timeout="5000">
      {{ errorMessage }}
      <template v-slot:action="{ attrs }">
        <v-btn text v-bind="attrs" @click="showError = false">
          关闭
        </v-btn>
      </template>
    </v-snackbar>

    <!-- 成功提示 -->
    <v-snackbar v-model="showSuccess" color="success" timeout="3000">
      {{ successMessage }}
      <template v-slot:action="{ attrs }">
        <v-btn text v-bind="attrs" @click="showSuccess = false">
          关闭
        </v-btn>
      </template>
    </v-snackbar>
  </div>
</template>

<script lang="ts">
import Vue from 'vue'
import GanttChart from '../GanttChart.vue'
import DAGVisualization from '../DAGVisualization.vue'

// @ts-ignore
declare module 'vue/types/vue' {
  interface Vue {
    dependencyFile: File | null
    performanceFile: File | null
    isScheduling: boolean
    refreshNodes: () => Promise<void>
    showErrorMessage: (message: string) => void
    showSuccessMessage: (message: string) => void
  }
}

interface NodeInfo {
  nodeId: string;
  computePower: number;
  networkLatency: number;
  cpuCapacity: number;
  memoryCapacity: number;
  gpuCapacity?: number;  // GPU容量（可选）
}

interface ScheduleResult {
  tasks: any[];
  makespan: number;
  averageUtilization: number;
  criticalPath: any[];
}

export default Vue.extend({
  components: {
    GanttChart,
    DAGVisualization
  },
  data() {
    return {
      dialog: false,
      showHelp: false,
      dependencyFile: null as File | null,
      performanceFile: null as File | null,
      clusterConfigFile: null as File | null,
      selectedAlgorithm: 'heft',
      algorithms: [
        { text: 'HEFT (异构最早完成时间)', value: 'heft' },
        { text: 'PEFT (预测最早完成时间)', value: 'peft' },
        { text: 'PPCFT (部分预测关键路径优先)', value: 'ppcft' }
      ],
      isScheduling: false,
      scheduleResult: null as ScheduleResult | null,
      nodes: [] as NodeInfo[],
      networkMatrix: null as number[][] | null,
      resultTab: 0,
      showError: false,
      errorMessage: '',
      showSuccess: false,
      successMessage: '',
      scheduleHeaders: [
        { text: '任务', value: 'taskId', width: 100 },
        { text: '任务名称', value: 'taskName', width: 120 },
        { text: '节点', value: 'nodeName', width: 100 },
        { text: '开始时间', value: 'startTime', width: 140 },
        { text: '结束时间', value: 'endTime', width: 140 },
        { text: '持续时间', value: 'duration', width: 100 },
        { text: '优先级', value: 'priority', width: 80 }
      ],
      taskInfoHeaders: [
        { text: '任务ID', value: 'taskId', width: 80 },
        { text: '任务名称', value: 'taskName', width: 120 },
        { text: 'CPU需求', value: 'cpuRequirement', width: 100 },
        { text: '内存需求', value: 'memoryRequirement', width: 100 },
        { text: 'GPU需求', value: 'gpuRequirement', width: 100 },
        { text: '计算成本', value: 'computationCost', width: 100 },
        { text: '依赖任务', value: 'dependencies', width: 150 },
        { text: 'Docker镜像', value: 'dockerImage', width: 200 }
      ],
      taskInfoList: [] as any[],
      dagLayout: 'TB' as string
    }
  },
  computed: {
    canSchedule(): boolean {
      return !!(this.dependencyFile && this.performanceFile && !this.isScheduling)
    }
  },
  watch: {
    performanceFile: {
      handler() {
        if (this.performanceFile) {
          this.parseTaskInfo()
        }
      },
      immediate: false
    },
    dependencyFile: {
      handler() {
        if (this.dependencyFile && this.performanceFile) {
          this.parseTaskInfo()
        }
      },
      immediate: false
    }
  },
  mounted() {
    this.refreshNodes()
  },
  methods: {
    async startScheduling() {
      if (!this.dependencyFile || !this.performanceFile) {
        this.showErrorMessage('请选择依赖矩阵和性能矩阵文件')
        return
      }

      this.isScheduling = true
      
      try {
        // 第一步：清理之前的所有资源
        await this.clearAllResources()
        
        // 第二步：解析集群配置文件（如果有的话）
        let clusterConfig = null
        if (this.clusterConfigFile) {
          try {
            clusterConfig = await this.parseClusterConfigFile()
            this.showSuccessMessage('集群配置文件解析成功')
            
            // 使用配置文件中的节点信息
            this.nodes = (clusterConfig as any).nodes.map((node: any) => ({
              nodeId: node.nodeId,
              computePower: node.computePower,
              networkLatency: node.networkLatency,
              cpuCapacity: node.cpuCapacity,
              memoryCapacity: node.memoryCapacity,
              gpuCapacity: node.gpuCapacity || 0  // 确保包含GPU配置
            }))
            
            // 存储网络矩阵
            if ((clusterConfig as any).networkMatrix && (clusterConfig as any).networkMatrix.matrix) {
              this.networkMatrix = (clusterConfig as any).networkMatrix.matrix
            }
          } catch (error) {
            this.showErrorMessage('集群配置文件解析失败：' + error.message)
            return
          }
        }
        
        // 第三步：模拟调度过程
        this.showSuccessMessage('开始执行DAG调度...')
        await new Promise(resolve => setTimeout(resolve, 2000))
        
        // 第四步：创建Kubernetes节点
        this.showSuccessMessage('正在创建集群节点...')
        await this.createKubernetesNodes()
        
        // 第五步：调用后端HEFT调度服务
        this.showSuccessMessage('正在执行HEFT调度算法...')
        const scheduleResult = await this.callBackendHEFTScheduler()
        this.scheduleResult = scheduleResult
        
        this.showSuccessMessage('DAG调度成功完成！')
        
        // 第七步：创建Kubernetes Pods
        await this.createKubernetesPods(scheduleResult)
        
      } catch (error) {
        console.error('调度错误:', error)
        this.showErrorMessage('调度过程中发生错误：' + error.message)
      } finally {
        this.isScheduling = false
      }
    },

    async downloadSampleFile(type: string) {
      try {
        let content = ''
        let filename = ''
        
        if (type === 'dependency') {
          filename = 'sample_dependency_matrix.txt'
          content = `# 任务依赖矩阵 (通信数据量，单位：MB)
#     T1   T2   T3   T4   T5
T1     0   18   12    9    0
T2     0    0   11   13   15
T3     0    0    0   19    8
T4     0    0    0    0   12
T5     0    0    0    0    0`
        } else if (type === 'performance') {
          filename = 'sample_performance_matrix.txt'
          content = `# 性能矩阵 (执行时间，单位：秒)
#     Node1  Node2  Node3
T1      14     16     9
T2      13     19    18
T3      11     13    19
T4      13      8    17
T5      12     14    10`
        } else if (type === 'cluster') {
          filename = 'sample_cluster_config.json'
          content = `{
  "nodes": [
    {
      "nodeId": "high-performance-node",
      "computePower": 2.0,
      "networkLatency": 5.0,
      "cpuCapacity": 16000,
      "memoryCapacity": 32768,
      "description": "高性能计算节点"
    },
    {
      "nodeId": "standard-node",
      "computePower": 1.0,
      "networkLatency": 10.0,
      "cpuCapacity": 8000,
      "memoryCapacity": 16384,
      "description": "标准计算节点"
    },
    {
      "nodeId": "edge-node",
      "computePower": 0.5,
      "networkLatency": 20.0,
      "cpuCapacity": 2000,
      "memoryCapacity": 4096,
      "description": "边缘计算节点"
    },
    {
      "nodeId": "gpu-node",
      "computePower": 3.0,
      "networkLatency": 8.0,
      "cpuCapacity": 12000,
      "memoryCapacity": 24576,
      "description": "GPU加速节点"
    }
  ],
  "networkMatrix": {
    "description": "节点间网络延迟矩阵 (毫秒)",
    "matrix": [
      [0, 5, 20, 8],
      [5, 0, 15, 12],
      [20, 15, 0, 25],
      [8, 12, 25, 0]
    ]
  },
  "metadata": {
    "version": "1.0",
    "description": "示例处理器集群配置",
    "created": "${new Date().toISOString()}"
  }
}`
        }
        
        const blob = new Blob([content], { type: 'text/plain' })
        const url = window.URL.createObjectURL(blob)
        const a = document.createElement('a')
        a.href = url
        a.download = filename
        document.body.appendChild(a)
        a.click()
        document.body.removeChild(a)
        window.URL.revokeObjectURL(url)
        
        this.showSuccessMessage(`示例文件 ${filename} 已下载`)
      } catch (error) {
        console.error('下载示例文件错误:', error)
        this.showErrorMessage('下载示例文件时发生错误')
      }
    },

    async parseClusterConfigFile() {
      if (!this.clusterConfigFile) {
        return null
      }

      return new Promise((resolve, reject) => {
        const reader = new FileReader()
        reader.onload = (e) => {
          try {
            const content = e.target?.result as string
            let config
            
            if (this.clusterConfigFile?.name.endsWith('.json')) {
              config = JSON.parse(content)
            } else if (this.clusterConfigFile?.name.endsWith('.yaml') || this.clusterConfigFile?.name.endsWith('.yml')) {
              // 简单的YAML解析（仅支持基本格式）
              config = this.parseSimpleYAML(content)
            } else {
              // 尝试JSON解析
              config = JSON.parse(content)
            }
            
            // 验证配置格式
            if (this.validateClusterConfig(config)) {
              resolve(config)
            } else {
              reject(new Error('集群配置文件格式不正确'))
            }
          } catch (error) {
            reject(new Error('集群配置文件解析失败：' + error.message))
          }
        }
        reader.onerror = () => reject(new Error('文件读取失败'))
        reader.readAsText(this.clusterConfigFile!)
      })
    },

    parseSimpleYAML(content: string) {
      // 简单的YAML解析实现（仅用于基本格式）
      const lines = content.split('\n')
      const result: any = { nodes: [] }
      let currentNode: any = null
      
      for (const line of lines) {
        const trimmed = line.trim()
        if (trimmed.startsWith('- nodeId:')) {
          if (currentNode) result.nodes.push(currentNode)
          currentNode = { nodeId: trimmed.split(':')[1].trim().replace(/['"]/g, '') }
        } else if (currentNode && trimmed.includes(':')) {
          const [key, value] = trimmed.split(':').map(s => s.trim())
          if (key && value) {
            currentNode[key] = isNaN(Number(value)) ? value.replace(/['"]/g, '') : Number(value)
          }
        }
      }
      if (currentNode) result.nodes.push(currentNode)
      
      return result
    },

    validateClusterConfig(config: any): boolean {
      if (!config || !config.nodes || !Array.isArray(config.nodes)) {
        return false
      }
      
      for (const node of config.nodes) {
        if (!node.nodeId || 
            typeof node.computePower !== 'number' ||
            typeof node.networkLatency !== 'number' ||
            typeof node.cpuCapacity !== 'number' ||
            typeof node.memoryCapacity !== 'number') {
          return false
        }
      }
      
      return true
    },

    async clearAllResources() {
      try {
        this.showSuccessMessage('正在清理之前的资源...')
        
        // 1. 删除所有DAG相关的Pods
        await this.clearDAGPods()
        
        // 2. 等待一段时间确保资源清理完成
        await new Promise(resolve => setTimeout(resolve, 2000))
        
        // 3. 重新加载节点信息
        await this.refreshNodes()
        
        this.showSuccessMessage('资源清理完成')
      } catch (error) {
        console.warn('资源清理过程中出现警告:', error)
        // 不阻止调度继续进行
      }
    },

    async clearDAGPods() {
      try {
        // 获取所有带有dag-scheduler标签的Pods
        const response = await this.$axios.get('http://localhost:3131/api/v1/namespaces/default/pods?labelSelector=dag-scheduler=true')
        
        if (response.data && response.data.items) {
          const deletionPromises = response.data.items.map((pod: any) => 
            this.$axios.delete(`http://localhost:3131/api/v1/namespaces/default/pods/${pod.metadata.name}`)
              .catch(error => console.warn(`删除Pod ${pod.metadata.name} 时出现警告:`, error))
          )
          
          await Promise.all(deletionPromises)
          console.log(`已删除 ${response.data.items.length} 个DAG相关的Pod`)
        }
      } catch (error) {
        console.warn('清理DAG Pods时出现警告:', error)
      }
    },

    async refreshNodes() {
      try {
        // 尝试从现有的K8s API获取节点信息
        const response = await this.$axios.get('http://localhost:3131/api/v1/nodes')
        
        if (response.data && response.data.items) {
          this.nodes = response.data.items.map((node: any) => ({
            nodeId: node.metadata.name,
            computePower: this.getNodeComputePower(node),
            networkLatency: 10.0, // 默认网络延迟
            cpuCapacity: this.getNodeCpuCapacity(node),
            memoryCapacity: this.getNodeMemoryCapacity(node),
            gpuCapacity: this.getNodeGpuCapacity(node) // 获取GPU容量
          }))
        } else {
          this.useDefaultNodes()
        }
      } catch (error) {
        console.warn('从K8s API获取节点信息失败，使用默认节点:', error)
        this.useDefaultNodes()
      }
    },

    useDefaultNodes() {
      // 使用默认节点信息 - 支持GPU资源
      this.nodes = [
        {
          nodeId: 'high-performance-node',
          computePower: 2.0,          // 计算能力倍数
          networkLatency: 5.0,        // 网络延迟(ms)
          cpuCapacity: 16000,         // CPU容量(millicores)
          memoryCapacity: 32768,      // 内存容量(MB)
          gpuCapacity: 0              // GPU容量（此节点无GPU）
        },
        {
          nodeId: 'standard-node',
          computePower: 1.0,
          networkLatency: 10.0,
          cpuCapacity: 8000,
          memoryCapacity: 16384,
          gpuCapacity: 0              // GPU容量（此节点无GPU）
        },
        {
          nodeId: 'edge-node',
          computePower: 0.5,
          networkLatency: 20.0,
          cpuCapacity: 2000,
          memoryCapacity: 4096,
          gpuCapacity: 0              // GPU容量（此节点无GPU）
        },
        {
          nodeId: 'gpu-node',
          computePower: 3.0,          // GPU加速节点
          networkLatency: 8.0,
          cpuCapacity: 12000,
          memoryCapacity: 24576,
          gpuCapacity: 4              // GPU容量（4个GPU）
        },
        {
          nodeId: 'high-gpu-node',
          computePower: 4.0,          // 高性能GPU节点
          networkLatency: 6.0,
          cpuCapacity: 20000,
          memoryCapacity: 65536,
          gpuCapacity: 8              // GPU容量（8个GPU）
        }
      ] as NodeInfo[]
    },

    getNodeComputePower(node: any) {
      // 基于节点的CPU容量估算计算能力
      const cpu = this.getNodeCpuCapacity(node)
      return Math.max(0.5, cpu / 4000) // 基准4000m CPU = 1.0计算能力
    },

    getNodeCpuCapacity(node: any) {
      if (node.status && node.status.capacity && node.status.capacity.cpu) {
        const cpu = node.status.capacity.cpu
        if (cpu.endsWith('m')) {
          return parseInt(cpu.slice(0, -1))
        } else {
          return parseInt(cpu) * 1000
        }
      }
      return 4000 // 默认4000m
    },

    getNodeMemoryCapacity(node: any) {
      if (node.status && node.status.capacity && node.status.capacity.memory) {
        const memory = node.status.capacity.memory
        if (memory.endsWith('Ki')) {
          return Math.floor(parseInt(memory.slice(0, -2)) / 1024) // 转换为MB
        } else if (memory.endsWith('Mi')) {
          return parseInt(memory.slice(0, -2))
        } else if (memory.endsWith('Gi')) {
          return parseInt(memory.slice(0, -2)) * 1024
        }
      }
      return 8192 // 默认8GB
    },

    getNodeGpuCapacity(node: any) {
      // 从节点的status.capacity中获取GPU容量
      if (node.status && node.status.capacity && node.status.capacity['nvidia.com/gpu']) {
        return parseInt(node.status.capacity['nvidia.com/gpu']) || 0
      }
      // 也检查allocatable中的GPU信息
      if (node.status && node.status.allocatable && node.status.allocatable['nvidia.com/gpu']) {
        return parseInt(node.status.allocatable['nvidia.com/gpu']) || 0
      }
      return 0 // 默认无GPU
    },

    // 解析DAG文件
    async parseDAGFiles() {
      try {
        // 解析依赖矩阵文件
        const dependencyMatrix = await this.parseDependencyMatrix()
        
        // 解析性能矩阵文件
        const performanceMatrix = await this.parsePerformanceMatrix()
        
        // 构建DAG任务
        const dagTasks = this.buildDAGTasks(dependencyMatrix, performanceMatrix)
        
        // 验证DAG
        this.validateDAG(dagTasks)
        
        return dagTasks
      } catch (error: any) {
        throw new Error(`DAG文件解析失败: ${error.message}`)
      }
    },

    // 解析依赖矩阵
    async parseDependencyMatrix() {
      return new Promise((resolve, reject) => {
        const reader = new FileReader()
        reader.onload = (e) => {
          try {
            const content = e.target?.result as string
            const lines = content.trim().split('\n')
            
            if (lines.length < 1) {
              throw new Error('依赖矩阵文件为空')
            }
            
            // 解析任务数量
            const taskCount = parseInt(lines[0].trim())
            if (isNaN(taskCount) || taskCount <= 0) {
              throw new Error('无效的任务数量')
            }
            
            if (lines.length < taskCount + 1) {
              throw new Error(`矩阵行数不足，期望 ${taskCount + 1} 行，实际 ${lines.length} 行`)
            }
            
            // 解析矩阵数据
            const matrix = []
            for (let i = 0; i < taskCount; i++) {
              const row = lines[i + 1].trim().split(/\s+/).map(val => parseFloat(val))
              if (row.length !== taskCount) {
                throw new Error(`第 ${i + 1} 行列数不正确，期望 ${taskCount} 列，实际 ${row.length} 列`)
              }
              matrix.push(row)
            }
            
            resolve({ taskCount, matrix })
          } catch (error) {
            reject(error)
          }
        }
        reader.onerror = () => reject(new Error('读取依赖矩阵文件失败'))
        reader.readAsText(this.dependencyFile!)
      })
    },

    // 解析性能矩阵
    async parsePerformanceMatrix() {
      return new Promise((resolve, reject) => {
        const reader = new FileReader()
        reader.onload = (e) => {
          try {
            const content = e.target?.result as string
            const lines = content.trim().split('\n')
            
            if (lines.length < 1) {
              throw new Error('性能矩阵文件为空')
            }
            
            // 解析任务数量
            const taskCount = parseInt(lines[0].trim())
            if (isNaN(taskCount) || taskCount <= 0) {
              throw new Error('无效的任务数量')
            }
            
            if (lines.length < taskCount + 1) {
              throw new Error(`性能矩阵行数不足，期望 ${taskCount + 1} 行，实际 ${lines.length} 行`)
            }
            
            // 解析任务性能数据
            const tasks = []
            for (let i = 0; i < taskCount; i++) {
              const fields = lines[i + 1].trim().split(/\s+/)
              if (fields.length < 6) { // 支持GPU：taskId computationCost memoryRequirement cpuRequirement gpuRequirement dockerImage
                throw new Error(`第 ${i + 1} 行字段数不足，期望至少6个字段，实际 ${fields.length} 个`)
              }
              
              tasks.push({
                taskId: parseInt(fields[0]),
                computationCost: parseFloat(fields[1]),
                memoryRequirement: parseFloat(fields[2]),
                cpuRequirement: parseFloat(fields[3]),
                gpuRequirement: parseFloat(fields[4]) || 0, // GPU需求（可选）
                dockerImage: fields[5]
              })
            }
            
            resolve({ taskCount, tasks })
          } catch (error) {
            reject(error)
          }
        }
        reader.onerror = () => reject(new Error('读取性能矩阵文件失败'))
        reader.readAsText(this.performanceFile!)
      })
    },

    // 构建DAG任务
    buildDAGTasks(dependencyMatrix: any, performanceMatrix: any) {
      const { taskCount } = dependencyMatrix
      const dagTasks = []
      
      for (let i = 0; i < taskCount; i++) {
        const perfData = performanceMatrix.tasks[i]
        
        // 构建依赖关系
        const dependencies = []
        const communicationData: any = {}
        
        for (let j = 0; j < taskCount; j++) {
          // 如果matrix[j][i] > 0，说明任务j是任务i的依赖
          if (dependencyMatrix.matrix[j][i] > 0) {
            dependencies.push(j)
            communicationData[j] = dependencyMatrix.matrix[j][i]
          }
        }
        
        dagTasks.push({
          taskId: perfData.taskId,
          name: `Task_${perfData.taskId}`,
          computationCost: perfData.computationCost,
          memoryRequirement: perfData.memoryRequirement,
          cpuRequirement: perfData.cpuRequirement,
          gpuRequirement: perfData.gpuRequirement || 0,
          dockerImage: perfData.dockerImage,
          dependencies,
          communicationData
        })
      }
      
      return dagTasks
    },

    // 验证DAG（检查是否有环）
    validateDAG(tasks: any[]) {
      const taskCount = tasks.length
      const inDegree = new Array(taskCount).fill(0)
      
      // 计算入度
      for (const task of tasks) {
        for (const dep of task.dependencies) {
          if (dep >= 0 && dep < taskCount) {
            inDegree[task.taskId]++
          }
        }
      }
      
      // 拓扑排序
      const queue = []
      for (let i = 0; i < taskCount; i++) {
        if (inDegree[i] === 0) {
          queue.push(i)
        }
      }
      
      let processedCount = 0
      while (queue.length > 0) {
        const current = queue.shift()!
        processedCount++
        
        // 查找当前任务的后继任务
        for (const task of tasks) {
          if (task.dependencies.includes(current)) {
            inDegree[task.taskId]--
            if (inDegree[task.taskId] === 0) {
              queue.push(task.taskId)
            }
          }
        }
      }
      
      if (processedCount !== taskCount) {
        throw new Error('DAG中存在环，这不是一个有效的有向无环图')
      }
    },

    // 调用后端HEFT调度服务
    async callBackendHEFTScheduler() {
      try {
        // 创建FormData对象
        const formData = new FormData()
        formData.append('dependencyMatrix', this.dependencyFile!)
        formData.append('performanceMatrix', this.performanceFile!)
        formData.append('algorithm', this.selectedAlgorithm)
        
        // 如果有集群配置文件，也一并上传
        if (this.clusterConfigFile) {
          formData.append('clusterConfig', this.clusterConfigFile)
        }
        
        // 调用后端API
        const response = await this.$axios.post('http://localhost:8080/api/dag/upload', formData, {
          headers: {
            'Content-Type': 'multipart/form-data'
          }
        })
        
        // 直接使用后端返回的结构，不依赖success字段
        if (response.data && response.data.scheduleResult) {
          const backendResult = response.data.scheduleResult
          const ganttChart = response.data.ganttChart
          
          // 转换后端结果格式为前端需要的格式
          return {
            algorithm: this.selectedAlgorithm.toUpperCase(),
            makespan: backendResult.makespan || 0, // 直接使用纳秒，让formatDuration函数处理转换
            averageUtilization: backendResult.averageUtilization || 0,
            criticalPath: backendResult.criticalPath || [],
            summary: {
              totalTasks: backendResult.tasks?.length || 0,
              totalNodes: this.nodes.length,
              makespan: backendResult.makespan || 0, // 直接使用纳秒，让formatDuration函数处理转换
              avgResourceUtilization: ((backendResult.averageUtilization || 0) * 100).toFixed(2),
              criticalPath: backendResult.criticalPath || [],
              parallelismDegree: ganttChart?.summary?.parallelismDegree || 1.0
            },
            tasks: (backendResult.tasks || []).map((task: any) => ({
              taskId: task.taskId || task.taskID,
              taskName: task.taskName,
              nodeName: task.nodeName,
              startTime: task.startTime,
              endTime: task.endTime,
              duration: task.duration || (new Date(task.endTime).getTime() - new Date(task.startTime).getTime()),
              status: 'Scheduled',
              cpuRequest: task.cpuUsage || 100,
              memoryRequest: task.memoryUsage || 512,
              gpuRequest: 0, // TODO: 从后端获取GPU使用信息
              isInCriticalPath: (backendResult.criticalPath || []).includes(task.taskId),
              priority: task.priority || 0
            })),
            ganttChart: ganttChart // 包含甘特图数据
          }
        } else {
          throw new Error(response.data.error || '后端调度服务返回错误')
        }
      } catch (error: any) {
        console.error('调用后端HEFT调度服务失败:', error)
        if (error.response) {
          throw new Error(`后端调度服务错误: ${error.response.data?.error || error.message}`)
        } else {
          throw new Error(`网络错误: ${error.message}`)
        }
      }
    },



    async createKubernetesNodes() {
      try {
        let createdCount = 0
        for (const node of this.nodes) {
          const nodeSpec = {
            apiVersion: 'v1',
            kind: 'Node',
            metadata: {
              name: node.nodeId,
              labels: {
                'dag-scheduler': 'true',
                'node-type': 'compute',
                'kubernetes.io/os': 'linux',
                'kubernetes.io/arch': 'amd64'
              },
              annotations: {
                'dag-scheduler/compute-power': node.computePower.toString(),
                'dag-scheduler/network-latency': node.networkLatency.toString(),
                'dag-scheduler/created-by': 'dag-scheduler',
                // 存储网络矩阵信息（如果有的话）
                ...(this.networkMatrix ? {
                  'dag-scheduler/network-matrix': JSON.stringify(this.networkMatrix),
                  'dag-scheduler/node-index': this.nodes.indexOf(node).toString()
                } : {})
              }
            },
            spec: {
              taints: [] // 无污点，允许调度
            },
              status: {
                capacity: {
                  cpu: `${node.cpuCapacity}m`,
                  memory: `${node.memoryCapacity}Mi`,
                  pods: '110',
                  ...(node.gpuCapacity && node.gpuCapacity > 0 ? { 'nvidia.com/gpu': node.gpuCapacity.toString() } : {})
                },
                allocatable: {
                  cpu: `${node.cpuCapacity}m`,
                  memory: `${node.memoryCapacity}Mi`,
                  pods: '110',
                  ...(node.gpuCapacity && node.gpuCapacity > 0 ? { 'nvidia.com/gpu': node.gpuCapacity.toString() } : {})
                },
              phase: 'Running',
              conditions: [
                {
                  type: 'Ready',
                  status: 'True',
                  lastHeartbeatTime: new Date().toISOString(),
                  lastTransitionTime: new Date().toISOString(),
                  reason: 'KubeletReady',
                  message: 'kubelet is posting ready status'
                },
                {
                  type: 'MemoryPressure',
                  status: 'False',
                  lastHeartbeatTime: new Date().toISOString(),
                  lastTransitionTime: new Date().toISOString(),
                  reason: 'KubeletHasSufficientMemory',
                  message: 'kubelet has sufficient memory available'
                },
                {
                  type: 'DiskPressure',
                  status: 'False',
                  lastHeartbeatTime: new Date().toISOString(),
                  lastTransitionTime: new Date().toISOString(),
                  reason: 'KubeletHasNoDiskPressure',
                  message: 'kubelet has no disk pressure'
                },
                {
                  type: 'PIDPressure',
                  status: 'False',
                  lastHeartbeatTime: new Date().toISOString(),
                  lastTransitionTime: new Date().toISOString(),
                  reason: 'KubeletHasSufficientPID',
                  message: 'kubelet has sufficient PID available'
                }
              ],
              addresses: [
                {
                  type: 'InternalIP',
                  address: `192.168.1.${100 + createdCount}`
                },
                {
                  type: 'Hostname',
                  address: node.nodeId
                }
              ],
              nodeInfo: {
                machineID: `machine-${node.nodeId}`,
                systemUUID: `system-${node.nodeId}`,
                bootID: `boot-${node.nodeId}`,
                kernelVersion: '5.4.0-generic',
                osImage: 'Ubuntu 20.04.3 LTS',
                containerRuntimeVersion: 'containerd://1.5.9',
                kubeletVersion: 'v1.30.2',
                kubeProxyVersion: 'v1.30.2',
                operatingSystem: 'linux',
                architecture: 'amd64'
              }
            }
          }

          const response = await this.$axios.post('http://localhost:3131/api/v1/nodes', nodeSpec)
          if (response.status === 201) {
            console.log(`成功创建节点: ${node.nodeId}`)
            createdCount++
          }
        }
        
        console.log(`总共创建了 ${createdCount} 个节点`)
        
        // 等待节点就绪
        await new Promise(resolve => setTimeout(resolve, 2000))
        
      } catch (error) {
        console.error('创建节点时发生错误:', error)
        throw new Error('节点创建失败: ' + error.message)
      }
    },

    async createKubernetesPods(scheduleResult: any) {
      try {
        let createdCount = 0
        for (const task of scheduleResult.tasks) {
          const podSpec = {
            apiVersion: 'v1',
            kind: 'Pod',
            metadata: {
              generateName: `dag-${task.taskId.toLowerCase()}-`,
              namespace: 'default',
              labels: {
                'dag-scheduler': 'true',
                'task-id': task.taskId,
                'algorithm': scheduleResult.algorithm.toLowerCase()
              },
              annotations: {
                'heft.scheduler/task-cost': '100',
                'heft.scheduler/target-node': task.nodeName,
                'heft.scheduler/scheduled': 'true',
                'heft.scheduler/start-time': task.startTime,
                'heft.scheduler/end-time': task.endTime
              }
            },
            spec: {
              containers: [{
                name: 'dag-task',
                image: 'registry.k8s.io/pause:3.5',
                resources: {
                  limits: {
                    cpu: `${task.cpuRequest}m`,
                    memory: `${task.memoryRequest}Mi`,
                    ...(task.gpuRequest && task.gpuRequest > 0 ? { 'nvidia.com/gpu': task.gpuRequest.toString() } : {})
                  },
                  requests: {
                    cpu: `${task.cpuRequest}m`,
                    memory: `${task.memoryRequest}Mi`,
                    ...(task.gpuRequest && task.gpuRequest > 0 ? { 'nvidia.com/gpu': task.gpuRequest.toString() } : {})
                  }
                }
              }],
              restartPolicy: 'Never'
            }
          }

          await this.$axios.post('http://localhost:3131/api/v1/namespaces/default/pods', podSpec)
          createdCount++
        }
        
        console.log(`成功创建了 ${createdCount} 个DAG任务Pod`)
        this.showSuccessMessage(`调度完成！已创建 ${createdCount} 个任务Pod`)
      } catch (error) {
        console.warn('创建Kubernetes Pods时出现警告:', error)
        // 不抛出错误，调度结果仍然有效
      }
    },

    exportResults() {
      if (!this.scheduleResult) return

      const data = {
        scheduleResult: this.scheduleResult,
        exportTime: new Date().toISOString()
      }

      const blob = new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' })
      const url = window.URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `dag_schedule_result_${new Date().getTime()}.json`
      document.body.appendChild(a)
      a.click()
      document.body.removeChild(a)
      window.URL.revokeObjectURL(url)

      this.showSuccessMessage('调度结果已导出')
    },

    getPerformanceColor(value: number): string {
      if (value >= 1.5) return 'green'
      if (value >= 1.0) return 'orange'
      return 'red'
    },

    isInCriticalPath(taskId: any): boolean {
      return !!(this.scheduleResult && this.scheduleResult.criticalPath.includes(taskId))
    },

    formatTime(timeStr: string): string {
      return new Date(timeStr).toLocaleTimeString()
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

    formatDurationDetailed(nanoseconds: number): string {
      const seconds = nanoseconds / 1000000000
      if (seconds < 1) {
        return `${(nanoseconds / 1000000).toFixed(2)}ms`
      } else if (seconds < 60) {
        return `精确值: ${seconds.toFixed(3)}秒`
      } else if (seconds < 3600) {
        const minutes = Math.floor(seconds / 60)
        const remainingSeconds = seconds % 60
        return `${minutes}分${remainingSeconds.toFixed(1)}秒`
      } else {
        const hours = Math.floor(seconds / 3600)
        const minutes = Math.floor((seconds % 3600) / 60)
        return `${hours}小时${minutes}分钟`
      }
    },

    showErrorMessage(message: string): void {
      this.errorMessage = message
      this.showError = true
    },

    showSuccessMessage(message: string): void {
      this.successMessage = message
      this.showSuccess = true
    },

    // 获取Docker镜像的短名称
    getImageShortName(fullImageName: string): string {
      if (!fullImageName) return 'unknown'
      const parts = fullImageName.split('/')
      const imageName = parts[parts.length - 1]
      const nameAndTag = imageName.split(':')
      return nameAndTag[0]
    },

    // 解析任务信息
    async parseTaskInfo(): Promise<void> {
      if (!this.performanceFile) return

      try {
        const content = await this.readFileContent(this.performanceFile)
        const lines = content.trim().split('\n')
        const taskCount = parseInt(lines[0])
        
        const taskInfoList: any[] = []
        for (let i = 0; i < taskCount; i++) {
          const lineIndex = i + 1 // 跳过第一行的任务数量
          if (lineIndex < lines.length) {
            const fields = lines[lineIndex].trim().split(/\s+/)
            if (fields.length >= 6) {
              taskInfoList.push({
                taskId: parseInt(fields[0]),
                taskName: `Task_${fields[0]}`,
                computationCost: parseFloat(fields[1]),
                cpuRequirement: parseInt(fields[2]),
                memoryRequirement: parseInt(fields[3]),
                gpuRequirement: parseInt(fields[4]),
                dockerImage: fields[5],
                dependencies: [] as number[] // 将在解析依赖矩阵后填充
              })
            }
          }
        }

        // 解析依赖关系
        if (this.dependencyFile) {
          const depContent = await this.readFileContent(this.dependencyFile)
          const depLines = depContent.trim().split('\n')
          const depTaskCount = parseInt(depLines[0])
          
          for (let i = 0; i < depTaskCount; i++) {
            if (i < taskInfoList.length) {
              // 解析第i行，找到任务i的后续依赖任务
              const depRow = depLines[i + 1].trim().split(/\s+/)
              for (let j = 0; j < depTaskCount; j++) {
                if (parseFloat(depRow[j]) > 0) {
                  // matrix[i][j] > 0 说明任务j依赖于任务i (i → j)
                  if (taskInfoList[j] && !taskInfoList[j].dependencies.includes(i)) {
                    taskInfoList[j].dependencies.push(i)
                  }
                }
              }
            }
          }
        }

        this.taskInfoList = taskInfoList
      } catch (error) {
        console.error('解析任务信息失败:', error)
        this.showErrorMessage('解析任务信息失败')
      }
    },

    // 读取文件内容
    readFileContent(file: File): Promise<string> {
      return new Promise((resolve, reject) => {
        const reader = new FileReader()
        reader.onload = (e) => resolve(e.target?.result as string)
        reader.onerror = (e) => reject(e)
        reader.readAsText(file)
      })
    }
  }
});
</script>
