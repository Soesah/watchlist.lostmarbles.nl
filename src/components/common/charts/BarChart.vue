<script setup lang="ts">
import { computed, ref } from "vue";
import {
  chartColors,
  type BarChartData,
  type Rect,
  type ChartData,
  type ChartInfo,
  getMaxValue
} from "./ChartsUtil";

const props = withDefaults(
  defineProps<{
    chartInfo?: ChartInfo;
    svgInternalWidth?: number;
    svgInternalHeight?: number;
    barWidthPercentage?: number;
    horizontalGrid?: number;
  }>(),
  {
    chartInfo: () => ({} as ChartInfo),
    svgInternalWidth: 4,
    svgInternalHeight: 2,
    barWidthPercentage: 90,
    horizontalGrid: 6
  }
);
const highlighted = ref(-1);
const viewBox = computed(
  () =>
    `0 0 ${props.svgInternalWidth} ${props.svgInternalHeight}`
);
const info = computed(() => props.chartInfo);
const total = computed(() =>
  info.value.data
    ? info.value.data.reduce((acc: number, data: ChartData) => acc + data.value, 0)
    : 0
);
const labels = computed(() =>
  total.value && info.value.data
    ? info.value.data.map(
        (data: ChartData) => `${data.name} (${data.value})`
      )
    : []
);
const horizontalGridlines = computed(() => {
  const lineOffset = props.svgInternalHeight / props.horizontalGrid;
  return Array.from(Array(props.horizontalGrid).keys())
    .map((index: number) => index * lineOffset)
    .reverse();
});

function maxValue(): number {
  return getMaxValue(
    Math.max.apply(
      null,
      (info.value.data || []).map((data: ChartData) => data.value)
    )
  );
}

function width(): number {
  return (
    (props.svgInternalWidth / (info.value.data?.length || 0)) *
    (props.barWidthPercentage / 100)
  );
}

function height(value: number): number {
  return (props.svgInternalHeight * value) / maxValue();
}

function xOffset(index: number): number {
  return (
    width() * index +
    (width() * (index + 1) * (100 - props.barWidthPercentage)) / 100
  );
}

function yOffset(value: number) {
  return props.svgInternalHeight - height(value);
}

const pathData = computed<BarChartData>(() =>
  total.value && info.value.data
    ? info.value.data.reduce(
        (acc: BarChartData, data: ChartData, index: number) => {
          const rect: Rect = {
            x: xOffset(index),
            y: yOffset(data.value),
            width: width(),
            height: height(data.value)
          };

          return {
            start: acc.start,
            data: [...acc.data, rect]
          };
        },
        {
          start: 0,
          data: []
        }
      )
    : {
        start: 0,
        data: []
      }
);

function getFillColor(index: number) {
  return chartColors[index];
}

function getGridNumber(index: number) {
  return Math.round((maxValue() / props.horizontalGrid) * (index + 1));
}

function highlight(index: number, set: boolean) {
  highlighted.value = set ? index : -1;
}
</script>

<template>
  <div class="bar-chart">
    <div class="chart">
      <svg :viewBox="viewBox" v-if="true">
        <g v-for="(line, index) in horizontalGridlines" :key="`${line}-grid`">
          <line class="grid-line" x1="0" :y1="line" x2="4" :y2="line" />
          <text class="grid-legend" :x="4 - 0.25" :y="line + 0.09">{{ getGridNumber(index)}}</text>
        </g>
        <rect
          v-for="(data, index) in pathData.data"
          :key="index"
          :x="data.x"
          :y="data.y"
          :width="data.width"
          :height="data.height"
          :style="`fill:${getFillColor(index)};`"
          class="bar"
          :class="{'bar-highlighted': highlighted === index}"
          @mouseenter="highlight(index, true)"
          @mouseleave="highlight(index, false)"
        />
        <g>
          <rect
            v-for="(data, index) in pathData.data"
            :key="`${index}-trans`"
            :x="data.x"
            :y="0"
            :width="data.width"
            :height="svgInternalHeight - data.height"
            :style="`fill:transparent;`"
            class="bar"
            @mouseenter="highlight(index, true)"
            @mouseleave="highlight(index, false)"
          />
        </g>
        <line class="axis" x1="0" y1="0" x2="0" y2="2" />
        <line class="axis" x1="0" y1="2" x2="4" y2="2" />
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
    </div>
  </div>
</template>
