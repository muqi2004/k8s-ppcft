<template>
  <div class="dag-visualization">
    <!-- 控制面板 -->
    <div class="dag-controls">
      <v-row align="center" class="mb-2">
        <v-col cols="auto">
          <v-btn-toggle v-model="layout" mandatory dense>
            <v-btn value="TB" small>
              <v-icon small>mdi-arrow-down</v-icon>
              <span class="ml-1">垂直</span>
            </v-btn>
            <v-btn value="LR" small>
              <v-icon small>mdi-arrow-right</v-icon>
              <span class="ml-1">水平</span>
            </v-btn>
          </v-btn-toggle>
        </v-col>
        <v-col cols="auto">
          <v-btn small outlined @click="fitToWindow">
            <v-icon small>mdi-fit-to-page</v-icon>
            <span class="ml-1">适应窗口</span>
          </v-btn>
        </v-col>
        <v-col cols="auto">
          <v-btn small outlined @click="resetZoom">
            <v-icon small>mdi-magnify-close</v-icon>
            <span class="ml-1">重置缩放</span>
          </v-btn>
        </v-col>
        <v-spacer></v-spacer>
        <v-col cols="auto">
          <div class="text-caption">
            缩放: {{ Math.round(scale * 100) }}%
          </div>
        </v-col>
      </v-row>
    </div>

    <!-- SVG容器 -->
    <div class="dag-container" ref="dagContainer">
      <svg 
        :width="actualSvgWidth" 
        :height="actualSvgHeight" 
        class="dag-svg"
        ref="dagSvg"
        :style="{ transform: `scale(${scale})`, transformOrigin: 'top left' }"
        @wheel="handleZoom"
      >
      <!-- 定义箭头标记 -->
      <defs>
        <marker
          id="arrowhead"
          markerWidth="10"
          markerHeight="7"
          refX="9"
          refY="3.5"
          orient="auto"
        >
          <polygon
            points="0 0, 10 3.5, 0 7"
            fill="#666"
          />
        </marker>
        <marker
          id="arrowhead-critical"
          markerWidth="10"
          markerHeight="7"
          refX="9"
          refY="3.5"
          orient="auto"
        >
          <polygon
            points="0 0, 10 3.5, 0 7"
            fill="#f44336"
          />
        </marker>
      </defs>

      <!-- 连接线 -->
      <g class="edges">
        <line
          v-for="edge in edges"
          :key="`${edge.from}-${edge.to}`"
          :x1="edge.x1"
          :y1="edge.y1"
          :x2="edge.x2"
          :y2="edge.y2"
          :stroke="edge.isCritical ? '#f44336' : '#666'"
          :stroke-width="edge.isCritical ? 3 : 2"
          :marker-end="edge.isCritical ? 'url(#arrowhead-critical)' : 'url(#arrowhead)'"
        />
      </g>

      <!-- 任务节点 -->
      <g class="nodes">
        <g
          v-for="node in nodes"
          :key="node.id"
          :transform="`translate(${node.x}, ${node.y})`"
          class="task-node"
          @click="selectTask(node)"
        >
          <!-- 节点背景 -->
          <rect
            :width="nodeWidth"
            :height="nodeHeight"
            :rx="8"
            :fill="getNodeColor(node)"
            :stroke="node.isCritical ? '#f44336' : '#1976d2'"
            :stroke-width="node.isCritical ? 3 : 2"
            class="node-rect"
          />
          
          <!-- 任务ID -->
          <text
            :x="nodeWidth / 2"
            :y="20"
            text-anchor="middle"
            class="task-id"
            fill="white"
            font-weight="bold"
            font-size="14"
          >
            T{{ node.id }}
          </text>
          
          <!-- 资源需求信息 -->
          <text
            :x="nodeWidth / 2"
            :y="35"
            text-anchor="middle"
            class="task-resources"
            fill="white"
            font-size="10"
          >
            {{ getResourceText(node) }}
          </text>
          
          <!-- GPU图标 -->
          <circle
            v-if="node.gpuRequirement > 0"
            :cx="nodeWidth - 15"
            :cy="15"
            r="8"
            fill="#9c27b0"
            stroke="white"
            stroke-width="2"
          />
          <text
            v-if="node.gpuRequirement > 0"
            :x="nodeWidth - 15"
            :y="19"
            text-anchor="middle"
            fill="white"
            font-size="10"
            font-weight="bold"
          >
            G
          </text>
        </g>
      </g>
    </svg>
    </div>

    <!-- 任务详情面板 -->
    <v-card
      v-if="selectedTask"
      class="task-detail-panel"
      max-width="300"
    >
      <v-card-title class="pb-2">
        <v-icon left color="primary">mdi-information</v-icon>
        任务 {{ selectedTask.id }} 详情
        <v-spacer></v-spacer>
        <v-btn icon small @click="selectedTask = null">
          <v-icon>mdi-close</v-icon>
        </v-btn>
      </v-card-title>
      <v-card-text class="pt-2">
        <v-row dense>
          <v-col cols="6">
            <div class="text-caption grey--text">CPU需求</div>
            <div class="text-body-2">{{ selectedTask.cpuRequirement }} mCPU</div>
          </v-col>
          <v-col cols="6">
            <div class="text-caption grey--text">内存需求</div>
            <div class="text-body-2">{{ selectedTask.memoryRequirement }} MB</div>
          </v-col>
          <v-col cols="6">
            <div class="text-caption grey--text">GPU需求</div>
            <div class="text-body-2">{{ selectedTask.gpuRequirement }} GPU</div>
          </v-col>
          <v-col cols="6">
            <div class="text-caption grey--text">计算成本</div>
            <div class="text-body-2">{{ selectedTask.computationCost.toFixed(1) }}s</div>
          </v-col>
          <v-col cols="12">
            <div class="text-caption grey--text">Docker镜像</div>
            <div class="text-body-2 text-truncate">{{ selectedTask.dockerImage }}</div>
          </v-col>
          <v-col cols="12" v-if="selectedTask.dependencies.length > 0">
            <div class="text-caption grey--text">依赖任务</div>
            <div>
              <v-chip
                v-for="dep in selectedTask.dependencies"
                :key="dep"
                x-small
                color="orange"
                outlined
                class="ma-1"
              >
                Task {{ dep }}
              </v-chip>
            </div>
          </v-col>
          <v-col cols="12" v-if="selectedTask.isCritical">
            <v-alert dense type="warning" class="mb-0">
              <v-icon left small>mdi-alert</v-icon>
              关键路径任务
            </v-alert>
          </v-col>
        </v-row>
      </v-card-text>
    </v-card>
  </div>
</template>

<script lang="ts">
import Vue from 'vue'

interface TaskNode {
  id: number
  taskName: string
  cpuRequirement: number
  memoryRequirement: number
  gpuRequirement: number
  computationCost: number
  dockerImage: string
  dependencies: number[]
  isCritical: boolean
  x: number
  y: number
}

interface Edge {
  from: number
  to: number
  x1: number
  y1: number
  x2: number
  y2: number
  isCritical: boolean
}

export default Vue.extend({
  name: 'DAGVisualization',
  props: {
    tasks: {
      type: Array,
      default: () => []
    },
    layout: {
      type: String,
      default: 'TB' // TB: top-bottom, LR: left-right
    },
    criticalPath: {
      type: Array,
      default: () => []
    }
  },
  data() {
    return {
      svgWidth: 800,
      svgHeight: 600,
      containerWidth: 800,
      containerHeight: 600,
      nodeWidth: 120,
      nodeHeight: 50,
      selectedTask: null as any,
      nodes: [] as TaskNode[],
      edges: [] as Edge[],
      scale: 1.0,
      minScale: 0.1,
      maxScale: 3.0
    }
  },
  computed: {
    actualSvgWidth(): number {
      return Math.max(this.svgWidth, this.containerWidth)
    },
    actualSvgHeight(): number {
      return Math.max(this.svgHeight, this.containerHeight)
    }
  },
  watch: {
    tasks: {
      handler() {
        this.calculateLayout()
      },
      immediate: true,
      deep: true
    },
    layout() {
      this.calculateLayout()
    },
    criticalPath() {
      this.calculateLayout()
    }
  },
  mounted() {
    this.updateSvgSize()
    window.addEventListener('resize', this.updateSvgSize)
  },
  beforeDestroy() {
    window.removeEventListener('resize', this.updateSvgSize)
  },
  methods: {
    updateSvgSize() {
      const container = this.$refs.dagContainer as HTMLElement
      if (container) {
        this.containerWidth = container.clientWidth
        this.containerHeight = Math.max(400, container.clientHeight)
        
        // 根据节点数量动态计算所需的SVG尺寸
        this.calculateRequiredSize()
      }
    },

    calculateRequiredSize() {
      if (this.nodes.length === 0) return
      
      // 计算所有节点的边界
      let minX = Infinity, maxX = -Infinity
      let minY = Infinity, maxY = -Infinity
      
      this.nodes.forEach(node => {
        minX = Math.min(minX, node.x)
        maxX = Math.max(maxX, node.x + this.nodeWidth)
        minY = Math.min(minY, node.y)
        maxY = Math.max(maxY, node.y + this.nodeHeight)
      })
      
      // 添加边距
      const margin = 100
      this.svgWidth = Math.max(this.containerWidth, maxX - minX + 2 * margin)
      this.svgHeight = Math.max(this.containerHeight, maxY - minY + 2 * margin)
    },

    handleZoom(event: WheelEvent) {
      event.preventDefault()
      
      const zoomFactor = 0.1
      const delta = event.deltaY > 0 ? -zoomFactor : zoomFactor
      
      const newScale = Math.max(this.minScale, Math.min(this.maxScale, this.scale + delta))
      this.scale = newScale
    },

    fitToWindow() {
      const container = this.$refs.dagContainer as HTMLElement
      if (!container || this.nodes.length === 0) return
      
      // 计算需要的缩放比例
      const scaleX = this.containerWidth / this.svgWidth
      const scaleY = this.containerHeight / this.svgHeight
      
      this.scale = Math.min(scaleX, scaleY, 1.0) // 不放大，只缩小
    },

    resetZoom() {
      this.scale = 1.0
    },

    calculateLayout() {
      if (!this.tasks || this.tasks.length === 0) {
        this.nodes = []
        this.edges = []
        return
      }

      // 创建节点
      this.nodes = this.tasks.map((task: any) => ({
        id: task.taskId,
        taskName: task.taskName,
        cpuRequirement: task.cpuRequirement,
        memoryRequirement: task.memoryRequirement,
        gpuRequirement: task.gpuRequirement,
        computationCost: task.computationCost,
        dockerImage: task.dockerImage,
        dependencies: task.dependencies || [],
        isCritical: this.criticalPath.includes(task.taskId),
        x: 0,
        y: 0
      }))

      // 计算布局
      if (this.layout === 'TB') {
        this.calculateTopBottomLayout()
      } else {
        this.calculateLeftRightLayout()
      }

      // 创建边
      this.createEdges()
      
      // 重新计算所需尺寸
      this.$nextTick(() => {
        this.calculateRequiredSize()
      })
    },

    calculateTopBottomLayout() {
      const levels = this.calculateLevels()
      const levelHeight = 100
      const nodeSpacing = 150
      
      levels.forEach((level, levelIndex) => {
        const startX = (this.svgWidth - (level.length - 1) * nodeSpacing) / 2
        level.forEach((nodeId, nodeIndex) => {
          const node = this.nodes.find(n => n.id === nodeId)
          if (node) {
            node.x = startX + nodeIndex * nodeSpacing - this.nodeWidth / 2
            node.y = levelIndex * levelHeight + 50
          }
        })
      })
    },

    calculateLeftRightLayout() {
      const levels = this.calculateLevels()
      const levelWidth = 180
      const nodeSpacing = 80
      
      levels.forEach((level, levelIndex) => {
        const startY = (this.svgHeight - (level.length - 1) * nodeSpacing) / 2
        level.forEach((nodeId, nodeIndex) => {
          const node = this.nodes.find(n => n.id === nodeId)
          if (node) {
            node.x = levelIndex * levelWidth + 50
            node.y = startY + nodeIndex * nodeSpacing - this.nodeHeight / 2
          }
        })
      })
    },

    calculateLevels(): number[][] {
      const levels: number[][] = []
      const visited = new Set<number>()
      const inDegree = new Map<number, number>()
      
      // 计算入度
      this.nodes.forEach(node => {
        inDegree.set(node.id, 0)
      })
      
      this.nodes.forEach(node => {
        node.dependencies.forEach(dep => {
          inDegree.set(node.id, (inDegree.get(node.id) || 0) + 1)
        })
      })
      
      // 拓扑排序
      let currentLevel = this.nodes.filter(node => (inDegree.get(node.id) || 0) === 0).map(n => n.id)
      
      while (currentLevel.length > 0) {
        levels.push([...currentLevel])
        currentLevel.forEach(nodeId => visited.add(nodeId))
        
        const nextLevel: number[] = []
        this.nodes.forEach(node => {
          if (!visited.has(node.id)) {
            const remainingDeps = node.dependencies.filter(dep => !visited.has(dep)).length
            if (remainingDeps === 0) {
              nextLevel.push(node.id)
            }
          }
        })
        
        currentLevel = nextLevel
      }
      
      return levels
    },

    createEdges() {
      this.edges = []
      
      this.nodes.forEach(node => {
        node.dependencies.forEach(depId => {
          const fromNode = this.nodes.find(n => n.id === depId)
          const toNode = node
          
          if (fromNode && toNode) {
            const isCritical = this.criticalPath.includes(fromNode.id) && this.criticalPath.includes(toNode.id)
            
            // 计算连接点
            let x1, y1, x2, y2
            
            if (this.layout === 'TB') {
              x1 = fromNode.x + this.nodeWidth / 2
              y1 = fromNode.y + this.nodeHeight
              x2 = toNode.x + this.nodeWidth / 2
              y2 = toNode.y
            } else {
              x1 = fromNode.x + this.nodeWidth
              y1 = fromNode.y + this.nodeHeight / 2
              x2 = toNode.x
              y2 = toNode.y + this.nodeHeight / 2
            }
            
            this.edges.push({
              from: fromNode.id,
              to: toNode.id,
              x1, y1, x2, y2,
              isCritical
            })
          }
        })
      })
    },

    getNodeColor(node: TaskNode): string {
      if (node.isCritical) {
        return '#f44336' // 红色 - 关键路径
      } else if (node.gpuRequirement > 0) {
        return '#9c27b0' // 紫色 - GPU任务
      } else {
        return '#1976d2' // 蓝色 - 普通任务
      }
    },

    getResourceText(node: TaskNode): string {
      const parts = []
      if (node.cpuRequirement > 0) parts.push(`${node.cpuRequirement}mCPU`)
      if (node.memoryRequirement > 0) parts.push(`${node.memoryRequirement}MB`)
      if (node.gpuRequirement > 0) parts.push(`${node.gpuRequirement}GPU`)
      return parts.join(' | ')
    },

    selectTask(node: TaskNode) {
      this.selectedTask = this.selectedTask?.id === node.id ? null : node
    }
  }
})
</script>

<style scoped>
.dag-visualization {
  position: relative;
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
}

.dag-controls {
  flex: 0 0 auto;
  padding: 8px;
  background: #f5f5f5;
  border-radius: 4px 4px 0 0;
  border: 1px solid #e0e0e0;
  border-bottom: none;
}

.dag-container {
  flex: 1 1 auto;
  overflow: auto;
  border: 1px solid #e0e0e0;
  border-radius: 0 0 4px 4px;
  background: #fafafa;
  position: relative;
}

.dag-svg {
  display: block;
  background: #fafafa;
  cursor: grab;
}

.dag-svg:active {
  cursor: grabbing;
}

.task-node {
  cursor: pointer;
  transition: all 0.2s ease;
}

.task-node:hover .node-rect {
  filter: brightness(1.1);
  stroke-width: 3;
}

.task-id {
  font-family: 'Roboto', sans-serif;
}

.task-resources {
  font-family: 'Roboto', sans-serif;
}

.task-detail-panel {
  position: absolute;
  top: 10px;
  right: 10px;
  z-index: 10;
  box-shadow: 0 4px 12px rgba(0,0,0,0.15);
}
</style>
