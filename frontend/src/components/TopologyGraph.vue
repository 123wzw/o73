<script setup lang="ts">
import { ref, onMounted, watch, onUnmounted, nextTick } from 'vue';
import * as d3 from 'd3';
import type { TopologyNode, TopologyEdge } from '../types';
import { getNodeColor, getLatencyColor } from '../utils/color';
import { formatLatency, formatPackets } from '../utils/format';

interface Props {
  nodes: TopologyNode[];
  edges: TopologyEdge[];
  selectedNode?: TopologyNode | null;
}

interface D3Node extends d3.SimulationNodeDatum {
  id: string;
  name: string;
  type: 'container' | 'external';
  ip: string;
  namespace: string;
}

interface D3Link extends d3.SimulationLinkDatum<D3Node> {
  source: string | D3Node;
  target: string | D3Node;
  latencyMs: number;
  packetCount: number;
  protocol: string;
}

const emit = defineEmits<{
  (e: 'selectNode', node: TopologyNode | null): void;
}>();

const props = withDefaults(defineProps<Props>(), {
  selectedNode: null,
});

const svgRef = ref<SVGSVGElement | null>(null);
const containerRef = ref<HTMLDivElement | null>(null);

let simulation: d3.Simulation<D3Node, D3Link> | null = null;
let svg: d3.Selection<SVGSVGElement, unknown, null, undefined> | null = null;
let g: d3.Selection<SVGGElement, unknown, null, undefined> | null = null;
let link: d3.Selection<SVGLineElement, D3Link, SVGGElement, unknown> | null = null;
let node: d3.Selection<SVGGElement, D3Node, SVGGElement, unknown> | null = null;
let linkLabel: d3.Selection<SVGTextElement, D3Link, SVGGElement, unknown> | null = null;
let defs: d3.Selection<SVGDefsElement, unknown, null, undefined> | null = null;

const initGraph = async () => {
  if (!svgRef.value || !containerRef.value) return;

  await nextTick();

  const width = containerRef.value.clientWidth;
  const height = containerRef.value.clientHeight;

  d3.select(svgRef.value).selectAll('*').remove();

  svg = d3.select(svgRef.value)
    .attr('width', width)
    .attr('height', height);

  defs = svg.append('defs');

  const zoom = d3.zoom<SVGSVGElement, unknown>()
    .scaleExtent([0.1, 4])
    .on('zoom', (event) => {
      g?.attr('transform', event.transform);
    });

  svg.call(zoom);

  g = svg.append('g');

  const arrowMarker = defs.append('marker')
    .attr('id', 'arrow')
    .attr('viewBox', '0 -5 10 10')
    .attr('refX', 28)
    .attr('refY', 0)
    .attr('markerWidth', 6)
    .attr('markerHeight', 6)
    .attr('orient', 'auto');

  arrowMarker.append('path')
    .attr('d', 'M0,-5L10,0L0,5')
    .attr('fill', '#64748b');

  const d3Nodes: D3Node[] = props.nodes.map(n => ({
    ...n,
    x: width / 2 + (Math.random() - 0.5) * 200,
    y: height / 2 + (Math.random() - 0.5) * 200,
  }));

  const d3Links: D3Link[] = props.edges.map(e => ({
    source: e.source,
    target: e.target,
    latencyMs: e.latencyMs,
    packetCount: e.packetCount,
    protocol: e.protocol,
  }));

  simulation = d3.forceSimulation<D3Node>(d3Nodes)
    .force('link', d3.forceLink<D3Node, D3Link>(d3Links)
      .id((d: D3Node) => d.id)
      .distance((d: D3Link) => Math.max(100, 200 - d.latencyMs * 2))
      .strength(0.6))
    .force('charge', d3.forceManyBody().strength(-300))
    .force('center', d3.forceCenter(width / 2, height / 2))
    .force('collision', d3.forceCollide().radius(40));

  link = g.append('g')
    .attr('class', 'links')
    .selectAll('line')
    .data(d3Links)
    .enter()
    .append('line')
    .attr('stroke', (d: D3Link) => getLatencyColor(d.latencyMs))
    .attr('stroke-width', (d: D3Link) => Math.min(4, 1 + Math.log10(d.packetCount + 1)))
    .attr('stroke-opacity', 0.7)
    .attr('marker-end', 'url(#arrow)');

  linkLabel = g.append('g')
    .attr('class', 'link-labels')
    .selectAll('text')
    .data(d3Links)
    .enter()
    .append('text')
    .attr('class', 'link-label')
    .attr('text-anchor', 'middle')
    .attr('dominant-baseline', 'middle')
    .attr('fill', '#94a3b8')
    .attr('font-size', '9px')
    .attr('pointer-events', 'none')
    .text((d: D3Link) => formatLatency(d.latencyMs));

  node = g.append('g')
    .attr('class', 'nodes')
    .selectAll('g')
    .data(d3Nodes)
    .enter()
    .append('g')
    .attr('cursor', 'pointer')
    .call(d3.drag<SVGGElement, D3Node, unknown>()
      .on('start', dragstarted)
      .on('drag', dragged)
      .on('end', dragended));

  node.append('circle')
    .attr('r', 24)
    .attr('fill', (d: D3Node) => getNodeColor(d.type))
    .attr('stroke', (d: D3Node) => props.selectedNode?.id === d.id ? '#fff' : 'rgba(255,255,255,0.3)')
    .attr('stroke-width', (d: D3Node) => props.selectedNode?.id === d.id ? 3 : 1)
    .attr('filter', (d: D3Node) => `drop-shadow(0 0 8px ${getNodeColor(d.type)}40)`);

  node.append('circle')
    .attr('r', 28)
    .attr('fill', 'none')
    .attr('stroke', (d: D3Node) => getNodeColor(d.type))
    .attr('stroke-width', 1)
    .attr('stroke-opacity', 0)
    .attr('class', 'pulse-ring')
    .style('animation', (d: D3Node) => d.type === 'container' ? 'pulse 2s infinite' : 'none');

  node.append('text')
    .attr('text-anchor', 'middle')
    .attr('dominant-baseline', 'middle')
    .attr('fill', '#fff')
    .attr('font-size', '8px')
    .attr('font-weight', '600')
    .attr('pointer-events', 'none')
    .text((d: D3Node) => d.name.length > 8 ? d.name.substring(0, 8) + '...' : d.name);

  node.append('text')
    .attr('text-anchor', 'middle')
    .attr('dy', 38)
    .attr('fill', '#64748b')
    .attr('font-size', '9px')
    .attr('pointer-events', 'none')
    .text((d: D3Node) => d.ip);

  node.on('click', (event: MouseEvent, d: D3Node) => {
    event.stopPropagation();
    const originalNode = props.nodes.find(n => n.id === d.id);
    emit('selectNode', originalNode || null);
  });

  svg.on('click', () => {
    emit('selectNode', null);
  });

  simulation.on('tick', () => {
    link
      ?.attr('x1', (d: any) => d.source.x)
      .attr('y1', (d: any) => d.source.y)
      .attr('x2', (d: any) => d.target.x)
      .attr('y2', (d: any) => d.target.y);

    linkLabel
      ?.attr('x', (d: any) => (d.source.x + d.target.x) / 2)
      .attr('y', (d: any) => (d.source.y + d.target.y) / 2 - 8);

    node?.attr('transform', (d: D3Node) => `translate(${d.x}, ${d.y})`);
  });
};

function dragstarted(event: d3.D3DragEvent<SVGGElement, D3Node, unknown>, d: D3Node) {
  if (!event.active) simulation?.alphaTarget(0.3).restart();
  d.fx = d.x;
  d.fy = d.y;
}

function dragged(event: d3.D3DragEvent<SVGGElement, D3Node, unknown>, d: D3Node) {
  d.fx = event.x;
  d.fy = event.y;
}

function dragended(event: d3.D3DragEvent<SVGGElement, D3Node, unknown>, d: D3Node) {
  if (!event.active) simulation?.alphaTarget(0);
  d.fx = null;
  d.fy = null;
}

watch(() => [props.nodes, props.edges], () => {
  initGraph();
}, { deep: true });

watch(() => props.selectedNode, () => {
  if (node) {
    node.selectAll('circle:first-of-type')
      .attr('stroke', (d: D3Node) => props.selectedNode?.id === d.id ? '#fff' : 'rgba(255,255,255,0.3)')
      .attr('stroke-width', (d: D3Node) => props.selectedNode?.id === d.id ? 3 : 1);
  }
});

onMounted(() => {
  initGraph();
  window.addEventListener('resize', initGraph);
});

onUnmounted(() => {
  simulation?.stop();
  window.removeEventListener('resize', initGraph);
});
</script>

<template>
  <div class="bg-slate-800/50 rounded-xl border border-slate-700 p-6">
    <div class="flex items-center justify-between mb-4">
      <h3 class="text-sm font-semibold text-slate-200">网络拓扑图</h3>
      <div class="flex items-center gap-4 text-xs text-slate-400">
        <span class="flex items-center gap-1">
          <span class="w-3 h-3 rounded-full bg-cyan-500"></span>
          容器节点
        </span>
        <span class="flex items-center gap-1">
          <span class="w-3 h-3 rounded-full bg-slate-500"></span>
          外部节点
        </span>
      </div>
    </div>
    <div ref="containerRef" class="w-full min-h-[500px] relative">
      <svg ref="svgRef" class="w-full h-full" />
      <style>
        @keyframes pulse {
          0% { stroke-opacity: 0.8; r: 28; }
          50% { stroke-opacity: 0.2; r: 35; }
          100% { stroke-opacity: 0.8; r: 28; }
        }
        .pulse-ring {
          transform-origin: center;
        }
      </style>
    </div>
    <div v-if="selectedNode" class="mt-4 p-4 bg-slate-700/50 rounded-lg">
      <div class="flex items-center justify-between mb-2">
        <h4 class="font-semibold text-white">{{ selectedNode.name }}</h4>
        <span class="text-xs px-2 py-1 rounded" :class="selectedNode.type === 'container' ? 'bg-cyan-500/20 text-cyan-400' : 'bg-slate-500/20 text-slate-400'">
          {{ selectedNode.type === 'container' ? '容器' : '外部' }}
        </span>
      </div>
      <div class="text-sm text-slate-400 space-y-1">
        <p>IP: {{ selectedNode.ip }}</p>
        <p v-if="selectedNode.namespace">命名空间: {{ selectedNode.namespace }}</p>
      </div>
    </div>
  </div>
</template>
