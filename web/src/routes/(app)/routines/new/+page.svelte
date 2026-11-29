<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { goto } from '$app/navigation';
  import RoutineForm from '$lib/components/RoutineForm.svelte';
  import { exercises as exApi, routines, machines as machinesApi, supplements as supplementsApi } from '$lib/api/endpoints';
  import type { Exercise, Machine, Supplement } from '$lib/api/types';

  let allExercises: Exercise[] = [];
  let allMachines: Machine[] = [];
  let allSupplements: Supplement[] = [];

  onMount(async () => {
    const [r, m, s] = await Promise.all([exApi.list(), machinesApi.list(), supplementsApi.list()]);
    allExercises = r.exercises ?? [];
    allMachines = m.machines ?? [];
    allSupplements = s.supplements ?? [];
  });
</script>

<div class="app-shell">
  <RoutineForm
    {allExercises}
    machines={allMachines}
    supplements={allSupplements}
    submitLabel="Create"
    onSubmit={async (input) => {
      await routines.create(input);
      goto('/routines');
    }}
  />
</div>
