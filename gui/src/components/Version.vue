<script setup lang="ts">
import { getVersion } from '@tauri-apps/api/app';
import { ref } from 'vue';

const version = ref('');

getVersion().then(v => version.value = v);
</script>

<template>
	<section
		v-if="version"
		class="version"
		:title="`Installer version: ${version}`"
	>
		v{{ version }}
	</section>
</template>

<style scoped>
.version {
	position: fixed;
	bottom: 0;
	left: 0;
	padding: var(--gap-s);
	color: white;
	font-size: var(--font-size-xs);
	opacity: 0.25;
}
</style>
