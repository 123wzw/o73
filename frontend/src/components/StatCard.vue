<script setup lang="ts">
import { computed, ref, watch, onMounted } from 'vue';
import type { Component } from 'vue';

interface Props {
  title: string;
  value: number;
  formatter?: (value: number) => string;
  icon?: Component;
  color?: string;
  trend?: number;
}

const props = withDefaults(defineProps<Props>(), {
  formatter: (v: number) => v.toString(),
  color: 'cyan',
});

const displayValue = ref(0);
const isAnimating = ref(false);

const colorClasses = computed(() => {
  const colors: Record<string, { bg: string; border: string; text: string; glow: string }> = {
    cyan: {
      bg: 'from-cyan-500/10 to-cyan-600/5',
      border: 'border-cyan-500/30',
      text: 'text-cyan-400',
      glow: 'shadow-cyan-500/20',
    },
    purple: {
      bg: 'from-purple-500/10 to-purple-600/5',
      border: 'border-purple-500/30',
      text: 'text-purple-400',
      glow: 'shadow-purple-500/20',
    },
    emerald: {
      bg: 'from-emerald-500/10 to-emerald-600/5',
      border: 'border-emerald-500/30',
      text: 'text-emerald-400',
      glow: 'shadow-emerald-500/20',
    },
    amber: {
      bg: 'from-amber-500/10 to-amber-600/5',
      border: 'border-amber-500/30',
      text: 'text-amber-400',
      glow: 'shadow-amber-500/20',
    },
    rose: {
      bg: 'from-rose-500/10 to-rose-600/5',
      border: 'border-rose-500/30',
      text: 'text-rose-400',
      glow: 'shadow-rose-500/20',
    },
  };
  return colors[props.color] || colors.cyan;
});

const animateValue = (start: number, end: number, duration: number = 500) => {
  isAnimating.value = true;
  const startTime = performance.now();
  
  const animate = (currentTime: number) => {
    const elapsed = currentTime - startTime;
    const progress = Math.min(elapsed / duration, 1);
    
    const easeOutQuart = 1 - Math.pow(1 - progress, 4);
    displayValue.value = start + (end - start) * easeOutQuart;
    
    if (progress < 1) {
      requestAnimationFrame(animate);
    } else {
      displayValue.value = end;
      isAnimating.value = false;
    }
  };
  
  requestAnimationFrame(animate);
};

watch(() => props.value, (newVal, oldVal) => {
  animateValue(oldVal || 0, newVal);
}, { immediate: true });

onMounted(() => {
  displayValue.value = props.value;
});
</script>

<template>
  <div 
    class="relative p-6 rounded-xl border bg-gradient-to-br transition-all duration-300 hover:scale-[1.02] hover:shadow-lg"
    :class="[colorClasses.bg, colorClasses.border, colorClasses.glow]"
  >
    <div class="flex items-start justify-between">
      <div class="flex-1">
        <p class="text-sm text-slate-400 font-medium mb-2">{{ title }}</p>
        <p 
          class="text-3xl font-bold font-mono tracking-tight transition-all duration-300"
          :class="[colorClasses.text, { 'animate-pulse': isAnimating }]"
        >
          {{ formatter(displayValue) }}
        </p>
        <div v-if="trend !== undefined" class="flex items-center gap-1 mt-2">
          <span 
            class="text-xs font-medium"
            :class="trend >= 0 ? 'text-emerald-400' : 'text-rose-400'"
          >
            {{ trend >= 0 ? '↑' : '↓' }} {{ Math.abs(trend).toFixed(1) }}%
          </span>
          <span class="text-xs text-slate-500">较上一周期</span>
        </div>
      </div>
      <div 
        v-if="icon"
        class="w-12 h-12 rounded-lg flex items-center justify-center"
        :class="[colorClasses.bg, colorClasses.border]"
      >
        <component :is="icon" class="w-6 h-6" :class="colorClasses.text" />
      </div>
    </div>
    
    <div 
      class="absolute bottom-0 left-0 right-0 h-1 rounded-b-xl"
      :class="`bg-gradient-to-r ${colorClasses.text.replace('text', 'from')} to-transparent opacity-50`"
    />
  </div>
</template>
