<template>
  <div class="grid grid-cols-1 lg:grid-cols-2 gap-4 flex-1 min-h-0">
    <div class="flex flex-col min-h-[260px]">
      <slot name="left" />
    </div>
    <div class="flex flex-col min-h-[260px]">
      <slot name="right" />
    </div>
  </div>
</template>
