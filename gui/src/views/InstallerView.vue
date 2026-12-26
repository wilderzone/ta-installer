<script setup lang="ts">
import { ref } from 'vue';
import Background from '../components/Background.vue';
import Card from '../components/Card.vue';
import Configurator from '../components/Configurator.vue';
import DriversDialog from '../components/DriversDialog.vue';
import FocusOverlay from '../components/FocusOverlay.vue';
import Logo from '../components/Logo.vue';
import Scene from '../components/Scene.vue';
import Version from '../components/Version.vue';
import WindowButtons from '../components/WindowButtons.vue';

const driversDialogOpen = ref(false);
</script>

<template>
	<Background />
	<Scene scene="home" />
	<main :inert="driversDialogOpen">
		<Logo v-grid:logo />
		<Card v-grid:steps>
			<Configurator />
		</Card>
	</main>
	<Version />
	<DriversDialog v-model:open="driversDialogOpen" />
	<FocusOverlay />
	<WindowButtons />
</template>

<style scoped>
main {
	display: grid;
	grid-template:
		'.     logo      .' 3rem
		'.     .         .' 1fr
		'.     steps     .' 300px
		/ 1fr  600px     1fr;
	place-items: center;
	gap: var(--gap-m);
	height: 100%;
	min-height: 0;
}
</style>
