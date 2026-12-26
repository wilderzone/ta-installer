<script setup lang="ts">
import { computed } from 'vue';

const props = defineProps<{
	size: 's' | 'm' | 'l';
	message?: string;
}>();

const size = computed(() => ({ s: '0.7rem', m: '1rem', l: '1.5rem' })[props.size]);
const border = computed(() => ({ s: '0.25rem', m: '0.27rem', l: '0.3rem' })[props.size]);
const fontSize = computed(() => ({ s: '0.5rem', m: '0.7rem', l: '0.9rem' })[props.size]);
</script>

<template>
	<div class="spinner">
		<p v-if="message" class="message">{{ message }}</p>
	</div>
</template>

<style scoped>
.spinner {
	display: grid;
	place-items: center;
	margin: auto;
	padding: var(--gap-m);

	&::before {
		content: '';
		display: block;
		width: v-bind(size);
		height: v-bind(size);
		border: v-bind(border) solid var(--color-text);
		border-radius: 50%;
		mask-image: repeating-conic-gradient(
			from 0deg at center,
			transparent 0deg,
			black 120deg
		);
		animation: spinner 1s linear infinite;
	}

	& .message {
		color: var(--color-text-dim);
		font-size: v-bind(fontSize);
		font-style: italic;
		text-align: center;
	}
}

@keyframes spinner {
	0%   { transform: rotate(0deg); }
	100% { transform: rotate(360deg); }
}
</style>
