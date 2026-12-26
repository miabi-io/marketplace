<script setup lang="ts">
import { computed } from 'vue'
import {
  mdiAccountOutline,
  mdiAlertCircleOutline,
  mdiApi,
  mdiArrowLeft,
  mdiBookOpenPageVariantOutline,
  mdiBugOutline,
  mdiCheck,
  mdiChevronLeft,
  mdiChevronRight,
  mdiClose,
  mdiCompassOffOutline,
  mdiContentCopy,
  mdiClockOutline,
  mdiCubeOutline,
  mdiDatabaseOutline,
  mdiDownload,
  mdiFileDocumentOutline,
  mdiFilterRemoveOutline,
  mdiGithub,
  mdiHarddisk,
  mdiMagnify,
  mdiMagnifyClose,
  mdiOpenInNew,
  mdiPackageVariant,
  mdiPackageVariantRemove,
  mdiShieldCheckOutline,
  mdiSourceBranch,
  mdiTagOutline,
  mdiWeatherNight,
  mdiWeatherSunny,
} from '@mdi/js'

// Inline @mdi/js paths, not the @mdi/font webfont: ~20 glyphs vs ~1 MB of font and stylesheet.
const PATHS: Record<string, string> = {
  'account': mdiAccountOutline,
  'alert': mdiAlertCircleOutline,
  'api': mdiApi,
  'arrow-left': mdiArrowLeft,
  'book': mdiBookOpenPageVariantOutline,
  'bug': mdiBugOutline,
  'check': mdiCheck,
  'chevron-left': mdiChevronLeft,
  'chevron-right': mdiChevronRight,
  'close': mdiClose,
  'compass-off': mdiCompassOffOutline,
  'copy': mdiContentCopy,
  'clock': mdiClockOutline,
  'cube': mdiCubeOutline,
  'database': mdiDatabaseOutline,
  'download': mdiDownload,
  'external': mdiOpenInNew,
  'file': mdiFileDocumentOutline,
  'filter-remove': mdiFilterRemoveOutline,
  'github': mdiGithub,
  'harddisk': mdiHarddisk,
  'moon': mdiWeatherNight,
  'no-results': mdiMagnifyClose,
  'package': mdiPackageVariant,
  'package-gone': mdiPackageVariantRemove,
  'search': mdiMagnify,
  'shield': mdiShieldCheckOutline,
  'source-branch': mdiSourceBranch,
  'sun': mdiWeatherSunny,
  'tag': mdiTagOutline,
}

const props = withDefaults(defineProps<{ name: string; size?: number }>(), { size: 18 })
const path = computed(() => PATHS[props.name] ?? PATHS.package)
</script>

<template>
  <svg
    class="icon"
    :width="size"
    :height="size"
    viewBox="0 0 24 24"
    fill="currentColor"
    aria-hidden="true"
    focusable="false"
  >
    <path :d="path" />
  </svg>
</template>

<style scoped>
.icon {
  flex-shrink: 0;
  display: inline-block;
  vertical-align: -0.15em;
}
</style>
