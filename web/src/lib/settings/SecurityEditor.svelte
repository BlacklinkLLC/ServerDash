<script>
	import DevicesCard from './DevicesCard.svelte';
	import TwoStepCard from './TwoStepCard.svelte';

	let { user, settings } = $props();
</script>

<TwoStepCard {user} appName={settings.appName} />
<DevicesCard />
