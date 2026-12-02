<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useStore } from 'vuex';
import omdbService from '@/services/OMDBService';
import { Season, type SeasonType } from '@/models/SeasonModel';
import { Episode } from '@/models/EpisodeModel';
import { Series, type SeriesType } from '@/models/SeriesModel';
import { modalEvents } from '@/components/common/modal/modal';

const store = useStore();
const route = useRoute();
const router = useRouter();
const item = ref(new Series({} as SeriesType));
const season = ref(new Season({} as SeasonType));
const updating = ref(false);
let navs: string[] = [];
function clearNav() {
  for (const nav of navs) {
    if (store.state.navigation.some((entry: { to: string }) => entry.to === nav)) store.commit('removeNav', nav);
  }
  navs = [];
}
watch([() => store.state.item, () => route.params.nr], ([value, nr]) => {
  if (value?.title && value.path === route.params.path && value instanceof Series) {
    item.value = value.clone();
    season.value = item.value.getSeason(Number(nr)) || new Season({} as SeasonType);
  }
}, { immediate: true });
watch([() => route.params.path, () => route.params.nr], ([path, nr], _, onCleanup) => {
  let active = true;
  onCleanup(() => { active = false; clearNav(); });
  store.dispatch('getItemByPath', path).then((value: Series) => {
    if (!active || !value) return;
    navs = ['/view/' + value.path, '/edit/' + value.path + '/season/' + nr];
    store.commit('addNav', { name: value.title, to: navs[0] });
    store.commit('addNav', { name: 'Edit ' + value.title + ' Season ' + nr, to: navs[1] });
  });
}, { immediate: true });
onBeforeUnmount(clearNav);
async function edit() {
  item.value.updateSeason(season.value);
  await store.dispatch('editItem', item.value);
  router.go(-1);
}
function remove() {
  modalEvents.emit('openModal', {
    modal: 'confirm-delete-modal', name: item.value.title + ' Season ' + route.params.nr,
    confirm: onConfirmDelete,
  });
}
async function onConfirmDelete() {
  const current = store.state.item as Series;
  await store.dispatch('removeSeason', { item: current, season: current.getSeason(Number(route.params.nr)) });
  router.go(-1);
}
function isInSequence(episode: Episode) { return !season.value.getEpisodeByNr(episode.nr + 1); }
function addEpisode(episode: Episode | null) {
  const nr = episode ? episode.nr + 1 : 1;
  const newEpisode = season.value.createEpisode('NON-IMDB-EPISODE-ID-' + item.value.imdbID + '-' + season.value.nr + '-' + nr, nr, '');
  season.value.insertEpisode(nr - 1, newEpisode);
}
function removeEpisode(episode: Episode) { season.value.removeEpisode(episode); }
async function updateSeasons(series: Series) {
  updating.value = true;
  store.dispatch('info', `Updating seasons from OMDB '${item.value.title}'`);
  try {
    await omdbService.updateSeasons(series);
    season.value = item.value.getSeason(Number(route.params.nr)) || season.value;
  } finally { updating.value = false; }
}
function back() { router.go(-1); }
</script>

<template>
  <form name="itemForm" class="form" @submit.prevent="edit">
    <h2>
      Edit
      <i class="spaced" v-text="item.title"></i>
      <span class="dashed">
        season
        <span class="spaced" v-text="season.nr"></span>
      </span>
    </h2>
    <p>Update and complete the information for this season</p>

    <button
      class="update-season-button option"
      type="button"
      tooltip="'Update season episodes'|top"
      @click="updateSeasons(item)"
    >
      <i class="icon icon-series" v-show="!updating"></i>
      <i class="icon icon-spinner" v-show="updating"></i>
      Update season
    </button>

    <div class="form-item form-item-required">
      <label>Number</label>
      <input
        type="number"
        disabled
        required
        placeholder="1"
        class="year"
        v-model.number="season.nr"
      />
    </div>

    <div class="form-item form-item-required">
      <label>Year</label>
      <input type="number" required placeholder="2017" class="year" v-model.number="season.year" />
    </div>

    <h3>Episodes</h3>
    <ul class="episode-list" v-if="season.episodes && season.episodes.length">
      <li v-if="season.episodes.length && season.episodes[0].nr !== 1">
        <div class="form-item">
          <label></label>
          <div class="form-input-group form-input-group-right">
            <button class="add-button option" type="button" @click="addEpisode(null)">
              <i class="icon icon-plus"></i>
            </button>
          </div>
        </div>
      </li>
      <template v-if="season.episodes">
        <li v-for="episode in season.episodes" :key="episode.nr">
          <div class="form-item">
            <label>
              Episode
              <span v-text="episode.nr"></span>
            </label>
            <div class="form-input-group">
              <input type="number" required class="year" v-model.number="episode.nr" />
              <input type="text" required v-model="episode.title" />
              <button
                class="add-button option"
                type="button"
                @click="addEpisode(episode)"
                v-show="isInSequence(episode)"
              >
                <i class="icon icon-plus"></i>
              </button>
              <button class="add-button danger" type="button" @click="removeEpisode(episode)">
                <i class="icon icon-delete"></i>
              </button>
            </div>
          </div>
        </li>
      </template>
    </ul>

    <div class="buttons">
      <button type="submit">Edit</button>
      <button type="button" class="danger" @click="remove">Delete</button>
      <button type="button" class="option" @click="back">Cancel</button>
    </div>
  </form>
</template>
