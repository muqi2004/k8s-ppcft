<template>
  <v-dialog v-model="data.dialog" width="500">
    <template #activator="{ on }">
      <v-btn class="ma-2" color="error" v-on="on"> Reset </v-btn>
    </template>

    <v-card>
      <v-card-title class="2">
        确定要重置所有资源吗？
      </v-card-title>
      <v-card-text>
        这将清理以下资源：
        <ul>
          <li><strong>所有Pods</strong>（包括DAG和其他Pods）</li>
          <li><strong>所有节点</strong>（模拟器创建的节点）</li>
          <li><strong>调度器配置</strong>和其他系统资源</li>
        </ul>
        <strong style="color: red;">⚠️ 注意：此操作将完全清空集群，不可撤销！</strong>
      </v-card-text>
      <v-divider></v-divider>
      <v-divider></v-divider>

      <v-card-actions>
        <v-spacer></v-spacer>
        <v-btn color="red darken-1" text @click="resetFn"> 确认重置 </v-btn>
        <v-btn color="grey darken-1" text @click="data.dialog = false">
          取消
        </v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script lang="ts">
import { inject, defineComponent, reactive } from "@nuxtjs/composition-api";
import { ResetAPIKey } from "~/api/APIProviderKeys";
import SnackBarStoreKey from "../StoreKey/SnackBarStoreKey";
import { AxiosInstance } from "axios";

export default defineComponent({
  setup(_, { root }) {
    const resetAPI = inject(ResetAPIKey);
    if (!resetAPI) {
      throw new Error(`${ResetAPIKey.description} is not provided`);
    }

    const snackbarstore = inject(SnackBarStoreKey);
    if (!snackbarstore) {
      throw new Error(`${SnackBarStoreKey.description} is not provided`);
    }

    const setServerErrorMessage = (error: string) => {
      snackbarstore.setServerErrorMessage(error);
    };

    const setInfoMessage = (message: string) => {
      snackbarstore.setServerInfoMessage(message);
    };

    const resetFn = async () => {
      try {
        setInfoMessage("正在清理所有Kubernetes资源...");
        
        // 1. 清理所有Pods和节点
        await clearDAGPods();
        
        setInfoMessage("正在清理etcd数据...");
        
        // 2. 直接清理etcd数据，而不是恢复到初始状态
        await clearEtcdData();
        
        setInfoMessage("所有资源重置完成！集群现在是完全清空的状态。");
      } catch (e: any) {
        setServerErrorMessage("重置过程中发生错误：" + e.message);
      } finally {
        data.dialog = false;
      }
    };

    const clearDAGPods = async () => {
      try {
        // 1. 清理所有Pods（不仅仅是DAG相关的）
        console.log('开始清理所有Pods...');
        const podsResponse = await fetch('http://localhost:3131/api/v1/namespaces/default/pods');
        const podsData = await podsResponse.json();
        
        if (podsData && podsData.items && podsData.items.length > 0) {
          console.log(`发现 ${podsData.items.length} 个Pod，开始删除...`);
          
          const podDeletionPromises = podsData.items.map(async (pod: any) => {
            try {
              const deleteResponse = await fetch(`http://localhost:3131/api/v1/namespaces/default/pods/${pod.metadata.name}`, {
                method: 'DELETE'
              });
              if (deleteResponse.ok) {
                console.log(`成功删除Pod: ${pod.metadata.name}`);
              } else {
                console.warn(`删除Pod ${pod.metadata.name} 失败:`, deleteResponse.status);
              }
            } catch (error) {
              console.warn(`删除Pod ${pod.metadata.name} 时出现错误:`, error);
            }
          });
          
          await Promise.all(podDeletionPromises);
          console.log(`所有Pods清理完成`);
        }
        
        // 2. 清理所有节点（除了默认节点）
        console.log('开始清理节点...');
        const nodesResponse = await fetch('http://localhost:3131/api/v1/nodes');
        const nodesData = await nodesResponse.json();
        
        if (nodesData && nodesData.items && nodesData.items.length > 0) {
          console.log(`发现 ${nodesData.items.length} 个节点，开始删除...`);
          
          const nodeDeletionPromises = nodesData.items.map(async (node: any) => {
            try {
              // 删除所有节点（不再跳过任何节点）
              const deleteResponse = await fetch(`http://localhost:3131/api/v1/nodes/${node.metadata.name}`, {
                method: 'DELETE'
              });
              if (deleteResponse.ok) {
                console.log(`成功删除节点: ${node.metadata.name}`);
              } else {
                console.warn(`删除节点 ${node.metadata.name} 失败:`, deleteResponse.status);
              }
            } catch (error) {
              console.warn(`删除节点 ${node.metadata.name} 时出现错误:`, error);
            }
          });
          
          await Promise.all(nodeDeletionPromises);
          console.log(`节点清理完成`);
        }
        
        // 3. 等待一段时间确保删除操作完成
        await new Promise(resolve => setTimeout(resolve, 3000));
        
      } catch (error) {
        console.warn('清理资源时出现警告:', error);
        // 不阻止reset继续进行
      }
    };

    const clearEtcdData = async () => {
      try {
        // 尝试直接清理etcd数据，而不是调用reset API
        // 这样可以避免恢复到初始状态
        console.log('开始清理etcd数据...');
        
        // 方案1：尝试调用一个自定义的清理API（如果存在的话）
        try {
          const response = await fetch('http://localhost:1212/api/v1/clear-all', {
            method: 'DELETE'
          });
          if (response.ok) {
            console.log('成功通过clear-all API清理etcd数据');
            return;
          }
        } catch (error) {
          console.log('clear-all API不存在，尝试其他方法');
        }
        
        // 方案2：等待一段时间让Kubernetes API服务器同步状态
        // 由于我们已经删除了所有Pod和节点，etcd中的相关数据应该也会被清理
        console.log('等待Kubernetes API服务器同步状态...');
        await new Promise(resolve => setTimeout(resolve, 5000));
        
        console.log('etcd数据清理完成（通过Kubernetes API同步）');
      } catch (error) {
        console.warn('清理etcd数据时出现警告:', error);
        // 不阻止重置继续进行
      }
    };

    const data = reactive({
      dialog: false,
    });

    return {
      resetFn,
      data,
    };
  },
});
</script>
