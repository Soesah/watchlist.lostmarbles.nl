<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useStore } from "vuex";
import Choice from "@/components/common/choice/Choice.vue";
import ListInput from "@/components/common/list-input/ListInput.vue";
import { WatchItemFactory, type WatchlistItems } from "@/services/WatchItemFactory";
import omdbService from "@/services/OMDBService";
import { WatchlistType } from "@/core/models/BaseModel";
import { Season } from "@/models/SeasonModel";
import { DateTimeUtil } from "@/core/util/DateTimeUtil";
import { Series } from "@/models/SeriesModel";
import { ResultItem } from "@/models/ResultItemModel";
import { Results } from "@/models/ResultsModel";

const props = defineProps<{ modelValue?: WatchlistItems }>();
const emit = defineEmits<{
  (event: "update:modelValue", value: WatchlistItems): void;
}>();
const store = useStore<any>();
const item = ref<any>(WatchItemFactory.create(props.modelValue as any));
const searching = ref(false);
const updating = ref(false);
const suggestions = ref<any[]>([]);
const count = ref(0);
const types = computed(() =>
  WatchItemFactory.getTypeList().filter(
    (type) => type.value !== WatchlistType.Franchise
  )
);
const seasons = computed<Season[]>(() =>
  item.value instanceof Series ? item.value.seasons : []
);

watch(
  () => props.modelValue,
  () => {
    item.value = WatchItemFactory.create(props.modelValue as any);
  },
  { deep: true }
);

watch(
  () => item.value.type,
  (type) => {
    WatchItemFactory.change(item.value, type).then((changedItem: any) => {
      item.value = changedItem;
      update();
    });
  }
);

function update() {
  emit("update:modelValue", item.value);
}

function search() {
  const messageId = store.dispatch("info", "Searching OMDB...");
  searching.value = true;
  if (item.value && item.value.title) {
    searching.value = true;
    const year =
      item.value.type !== WatchlistType.Franchise
        ? item.value.year
        : DateTimeUtil.year();
    omdbService.search(item.value.title, year ? year : null).then(
      (res: Results) => {
        messageId.then((id: string) => store.dispatch("dismiss", id));
        searching.value = false;
        suggestions.value = res.results;
        count.value = res.count;
      },
      () => {
        searching.value = false;
      }
    );
  }
}

function clear() {
  suggestions.value = [];
  count.value = 0;
}

function choose(suggestion: { imdbID: string }) {
  const imdbID = suggestion.imdbID;
  const date_added = item.value.date_added;
  searching.value = true;
  suggestions.value = [];

  const messageId = store.dispatch(
    "info",
    `Retrieving OMDB data for '${item.value.title}'`
  );
  omdbService.get(imdbID).then(
    (data: ResultItem) => {
      searching.value = false;
      WatchItemFactory.change(item.value, data.type).then((changedItem: any) => {
        const year = data.year;

        changedItem.previousImdbID = changedItem.imdbID;
        changedItem.imdbID = data.imdbID;
        changedItem.title = data.title;
        changedItem.date_added = date_added;
        changedItem.actors = data.actors;
        if (isMovie(changedItem)) {
          changedItem.plot = data.plot;
          changedItem.director = data.director;
          changedItem.length = data.runtime;
        } else if (isGame(changedItem)) {
          changedItem.plot = data.plot;
        }
        if (isSeries(changedItem)) {
          changedItem.plot = data.plot;
          changedItem.addSeason(year);
        } else {
          changedItem.year = year;
        }
        item.value = changedItem;
        messageId.then((id: string) => store.dispatch("dismiss", id));
        update();
      });
    },
    () => {
      searching.value = false;
    }
  );
}

function isDocumentary(value: any): boolean {
  return value.type === WatchlistType.Documentary;
}

function isGame(value: any): boolean {
  return value.type === WatchlistType.Game;
}

function isMovie(value: any): boolean {
  return value.type === WatchlistType.Movie;
}

function isSeries(value: any): boolean {
  return value.type === WatchlistType.Series;
}

async function updateSeasons(_season: any, nr?: number) {
  store.dispatch(
    "info",
    `Updating seasons from OMDB '${item.value.title}'`
  );
  updating.value = true;
  const seasons = await omdbService.updateSeasons(item.value as Series);
  updating.value = false;
  update();
  (item.value as Series).seasons = seasons;
}

function addSeason(year: string | number) {
  (item.value as Series).addSeason(year ? parseInt(String(year)) + 1 : null);
  update();
}

function getTypeName(value: any) {
  return WatchItemFactory.getTypeName(value);
}
</script>

<template>
  <section class="item-fields">
    <div class="form-item form-item-required">
      <label>Type</label>
      <choice v-model="item.type" :items="types"></choice>
      <svg
        class="select-arrow"
        width="100px"
        height="63px"
        viewBox="0 0 100 63"
        version="1.1"
        xmlns="http://www.w3.org/2000/svg"
      >
        <polygon points="25.2873563 0 0 0 50 0 74.7126437 0 50 31.8333333" />
      </svg>
    </div>
    <div class="form-item form-item-required form-item-name">
      <label>Title</label>
      <div class="form-input-group">
        <input
          type="text"
          name="title"
          required
          autocomplete="off"
          v-focus
          placeholder="Title"
          v-model="item.title"
          @keyup.esc="clear"
          @input="update"
        />
        <button
          class="search-button action"
          type="button"
          @click="search"
          :disabled="searching || !item.title"
        >
          <i class="icon icon-search" v-show="!searching"></i>
          <i class="icon icon-spinner" v-show="searching"></i>
        </button>
        <ul class="suggestions" v-show="suggestions.length">
          <li
            v-for="suggestion in suggestions"
            :key="`${suggestion.imdbID}-${suggestion.title}-${suggestion.year}`"
          >
            <a href="javascript:void(0)" @click="choose(suggestion)">
              <i :class="'icon icon-' + getTypeName(suggestion.type)"></i>
              <span v-text="suggestion.title + '(' + suggestion.year + ')'"></span>
            </a>
          </li>
          <li class="suggestions-count">
            There are
            <span v-text="count"></span> results
          </li>
        </ul>
      </div>
    </div>
    <div class="form-item form-item-required" v-if="!isSeries(item)">
      <label>Year</label>
      <input
        type="number"
        required="true"
        placeholder="2017"
        class="year"
        v-model.number="item.year"
        @input="update"
      />
    </div>
    <div class="form-item" v-if="isMovie(item) || isSeries(item) || isGame(item)">
      <label>Plot</label>
      <textarea placeholder="Plot" v-model="item.plot" @input="update"></textarea>
    </div>
    <div class="form-item" v-if="isMovie(item) || isDocumentary(item)">
      <label>Director</label>
      <input type="text" placeholder="Name" v-model="item.director" @input="update" />
    </div>
    <div class="form-item" v-if="isMovie(item)">
      <label>Runtime</label>
      <input type="text" placeholder="100 min" class="length" v-model="item.length" @input="update" />
    </div>
    <div class="form-item" v-if="isGame(item)">
      <label>Genre</label>
      <input type="text" placeholder="FPS" v-model="item.genre" @input="update" />
    </div>
    <div class="form-item" v-if="isGame(item)">
      <label>Publisher</label>
      <input type="text" placeholder="..." v-model="item.publisher" @input="update" />
    </div>
    <ul class="series-list" v-if="isSeries(item)">
      <li v-for="(season, index) in seasons" :key="season.nr">
        <div class="form-item form-item-required">
          <label>
            Season
            <span v-text="index + 1"></span> year
          </label>
          <div class="form-input-group">
            <input
              type="number"
              required="true"
              :placeholder="String(2017 + index)"
              class="year"
              v-model.number="season.year"
            />
            <button
              class="update-button option"
              type="button"
              tooltip="'Update season episodes'|top"
              @click="updateSeasons(item)"
            >
              <i class="icon icon-series" v-show="!updating"></i>
              <i class="icon icon-spinner" v-show="updating"></i>
            </button>
            <button
              class="add-button option"
              type="button"
              tooltip="'Add a season'|top"
              @click="addSeason(season.year)"
              v-if="!item.finished"
            >
              <i class="icon icon-plus"></i>
            </button>
            <span class="bracketed season-episode-count" v-show="season.episodes.length">
              <span v-text="season.episodes.length"></span> episodes
            </span>
          </div>
        </div>
      </li>
    </ul>
    <div class="form-item form-item-checkbox" v-if="isSeries(item)">
      <input type="checkbox" id="item.finished" v-model="item.finished" @input="update" />
      <label for="item.finished">Finished</label>
    </div>
    <list-input :label="'Actors'" :placeholder="'Actor'" v-model="item.actors" @update:model-value="update"></list-input>
  </section>
</template>
