<script setup lang="ts">
import { computed } from "vue";
import versionInfo from "@/version.json";
import { Version as VersionModel } from "@/models/VersionModel";

const v = new VersionModel(versionInfo);
const version = computed(() => `Version ${v.version}`);
</script>

<template>
  <span class="version" v-text="version"></span>
</template>
