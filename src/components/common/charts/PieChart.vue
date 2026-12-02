<script setup lang="ts">
import { computed, ref } from "vue";
import {
  chartColors,
  percentageToSVGSlice,
  type ChartData,
  type ChartInfo
} from "./ChartsUtil";

const props = withDefaults(
  defineProps<{ chartInfo?: ChartInfo }>(),
  { chartInfo: () => ({} as ChartInfo) }
);
const highlighted = ref(-1);
const total = computed(() =>
  props.chartInfo.data
    ? props.chartInfo.data.reduce(
        (acc: number, data: ChartData) => acc + data.value,
        0
      )
    : 0
);
const labels = computed(() =>
  total.value && props.chartInfo.data
    ? props.chartInfo.data.map(
        (data: ChartData) =>
          `${data.name} (${Math.round((data.value / total.value) * 100)}%)`
      )
    : []
);
const pathData = computed<string[]>(() =>
  total.value && props.chartInfo.data
    ? percentageToSVGSlice(
        props.chartInfo.data.map((data: ChartData) => data.value / total.value)
      )
    : []
);

function getFillColor(index: number) {
  return chartColors[index];
}

function highlight(index: number, set: boolean) {
  highlighted.value = set ? index : -1;
}
</script>

<template>
  <div class="pie-chart">
    <div class="chart">
      <svg viewBox="-1 -1 2 2" style="transform: rotate(-90deg)" v-if="pathData.length">
        <path
          v-for="(path, index) in pathData"
          :key="index"
          :d="path"
          :fill="getFillColor(index)"
          @mouseenter="highlight(index, true)"
          @mouseleave="highlight(index, false)"
          class="slice"
          :class="{'slice-highlighted': highlighted === index}"
        ></path>
      </svg>
    </div>
    <div class="chart-info">
      <h3 v-if="chartInfo" v-text="chartInfo.title"></h3>
      <ul class="legend">
        <li
          v-for="(label, index) in labels"
          :key="index"
          @mouseenter="highlight(index, true)"
          @mouseleave="highlight(index, false)"
          class="legend-item"
          :class="{'legend-item-highlighted': highlighted === index}"
        >
          <span class="legend-item-label" :style="`background-color: ${getFillColor(index)} ;`"></span>
          <span v-text="label"></span>
        </li>
      </ul>
      <div v-if="false" class="slice-info">Hello world</div>
    </div>
  </div>
</template>
