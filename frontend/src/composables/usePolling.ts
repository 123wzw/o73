import { ref, onMounted, onUnmounted } from 'vue';

export function usePolling(callback: () => void, interval: number = 2000) {
  const isPolling = ref(false);
  let timer: number | null = null;

  const start = () => {
    if (isPolling.value) return;
    isPolling.value = true;
    callback();
    timer = window.setInterval(callback, interval);
  };

  const stop = () => {
    isPolling.value = false;
    if (timer) {
      clearInterval(timer);
      timer = null;
    }
  };

  const restart = (newInterval?: number) => {
    stop();
    if (newInterval) {
      interval = newInterval;
    }
    start();
  };

  onMounted(() => {
    start();
  });

  onUnmounted(() => {
    stop();
  });

  return {
    isPolling,
    start,
    stop,
    restart,
  };
}
