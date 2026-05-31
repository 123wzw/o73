<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue';

interface Props {
  items: any[];
  itemHeight: number;
  containerHeight: number;
  bufferSize?: number;
  keyField?: string;
}

const props = withDefaults(defineProps<Props>(), {
  bufferSize: 10,
  keyField: 'id'
});

const emit = defineEmits<{
  (e: 'scroll', event: Event): void;
  (e: 'loadMore'): void;
}>();

const containerRef = ref<HTMLElement | null>(null);
const scrollTop = ref(0);

const visibleCount = computed(() => {
  return Math.ceil(props.containerHeight / props.itemHeight) + props.bufferSize * 2;
});

const startIndex = computed(() => {
  const idx = Math.floor(scrollTop.value / props.itemHeight) - props.bufferSize;
  return Math.max(0, idx);
});

const endIndex = computed(() => {
  const idx = startIndex.value + visibleCount.value;
  return Math.min(props.items.length, idx);
});

const visibleItems = computed(() => {
  return props.items.slice(startIndex.value, endIndex.value);
});

const containerStyle = computed(() => ({
  height: `${props.containerHeight}px`,
  overflowY: 'auto' as const,
  position: 'relative' as const,
}));

const phantomStyle = computed(() => ({
  height: `${props.items.length * props.itemHeight}px`,
  position: 'absolute' as const,
  top: 0,
  left: 0,
  right: 0,
  zIndex: -1,
}));

const contentStyle = computed(() => ({
  transform: `translateY(${startIndex.value * props.itemHeight}px)`,
}));

const getItemKey = (item: any, index: number) => {
  if (props.keyField && item[props.keyField]) {
    return item[props.keyField];
  }
  return `item-${startIndex.value + index}`;
};

const handleScroll = (event: Event) => {
  if (!containerRef.value) return;
  
  scrollTop.value = containerRef.value.scrollTop;
  emit('scroll', event);

  const { scrollTop: st, scrollHeight, clientHeight } = containerRef.value;
  if (st + clientHeight >= scrollHeight - 100) {
    emit('loadMore');
  }
};

let resizeObserver: ResizeObserver | null = null;

onMounted(() => {
  if (containerRef.value && 'ResizeObserver' in window) {
    resizeObserver = new ResizeObserver(() => {
      if (containerRef.value) {
        scrollTop.value = containerRef.value.scrollTop;
      }
    });
    resizeObserver.observe(containerRef.value);
  }
});

onUnmounted(() => {
  if (resizeObserver) {
    resizeObserver.disconnect();
  }
});

watch(() => props.items, () => {
  if (containerRef.value && endIndex.value >= props.items.length) {
    const lastVisibleItem = Math.ceil((scrollTop.value + props.containerHeight) / props.itemHeight);
    if (lastVisibleItem >= props.items.length - 5) {
      emit('loadMore');
    }
  }
});

defineExpose({
  scrollTo: (index: number) => {
    if (containerRef.value) {
      containerRef.value.scrollTop = index * props.itemHeight;
    }
  },
  scrollToTop: () => {
    if (containerRef.value) {
      containerRef.value.scrollTop = 0;
    }
  },
});
</script>

<template>
  <div :style="containerStyle" ref="containerRef" @scroll="handleScroll">
    <div :style="phantomStyle" />
    <div :style="contentStyle">
      <slot
        v-for="(item, index) in visibleItems"
        :key="getItemKey(item, index)"
        :item="item"
        :index="startIndex + index"
        :is-visible="true"
      />
    </div>
  </div>
</template>
