<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import RoutineForm from '$lib/components/RoutineForm.svelte';
  import { exercises as exApi, routines, machines as machinesApi } from '$lib/api/endpoints';
  import type { Exercise, Machine } from '$lib/api/types';

  let allExercises: Exercise[] = [];
  let allMachines: Machine[] = [];

  onMount(async () => {
    const [r, m] = await Promise.all([exApi.list(), machinesApi.list()]);
    allExercises = r.exercises ?? [];
    allMachines = m.machines ?? [];
  });
</script>

<div class="app-shell">
  <RoutineForm
    {allExercises}
    machines={allMachines}
    submitLabel="Create"
    onSubmit={async (input) => {
      await routines.create(input);
      goto('/routines');
    }}
  />
</div>
