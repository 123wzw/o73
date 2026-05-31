import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router';
import Dashboard from '@/pages/Dashboard.vue';
import Topology from '@/pages/Topology.vue';
import Heatmap from '@/pages/Heatmap.vue';
import Flows from '@/pages/Flows.vue';
import Containers from '@/pages/Containers.vue';

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    redirect: '/dashboard',
  },
  {
    path: '/dashboard',
    name: 'dashboard',
    component: Dashboard,
    meta: { title: '仪表盘', icon: 'LayoutDashboard' },
  },
  {
    path: '/topology',
    name: 'topology',
    component: Topology,
    meta: { title: '拓扑图', icon: 'Network' },
  },
  {
    path: '/heatmap',
    name: 'heatmap',
    component: Heatmap,
    meta: { title: '热力图', icon: 'Grid3X3' },
  },
  {
    path: '/flows',
    name: 'flows',
    component: Flows,
    meta: { title: '流量列表', icon: 'List' },
  },
  {
    path: '/containers',
    name: 'containers',
    component: Containers,
    meta: { title: '容器列表', icon: 'Boxes' },
  },
];

const router = createRouter({
  history: createWebHistory(),
  routes,
});

router.beforeEach((to, _from, next) => {
  document.title = `eBPF 网络监控 - ${to.meta.title || '监控系统'}`;
  next();
});

export default router;
