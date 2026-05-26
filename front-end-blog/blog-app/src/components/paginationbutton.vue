<template>
  <div class="pagination">
    <button class="prevPage-btn" @click="$emit('update-page', currentPage - 1)" :disabled="currentPage === 1"> 
      prev
    </button>

    <button
      v-for="page in visiblePages"
      :key="page"
      @click="$emit('update-page', page)"
      :class="{ active: currentPage === page }"
    >
      {{ page }}
    </button>

    <button class="nextPage-btn" @click="$emit('update-page', currentPage + 1)" :disabled="currentPage === totalPages">
      next
    </button>
  </div>
</template>

<script>
export default {
  name: "Pagination",
  props: {
    currentPage: Number,
    perPage: Number,
    totalPosts: Number
  },
  computed: {
    totalPages() {
      return Math.ceil(this.totalPosts / this.perPage);
    },
    visiblePages() {
      const pages = [];
      const maxVisible = 5;
      let start = Math.max(1, this.currentPage - Math.floor(maxVisible / 2));
      let end = start + maxVisible - 1;

      if (end > this.totalPages) {
        end = this.totalPages;
        start = Math.max(1, end - maxVisible + 1);
      }

      for (let i = start; i <= end; i++) {
        pages.push(i);
      }

      return pages;
    }
  }
};
</script>

<style>
.pagination {
  display: flex;
  justify-content: center;
  margin-top: 20px;
  gap: 8px;
  flex-wrap: wrap;
}

.pagination button {
  padding: 6px 12px;
  border: 1px solid #ccc;
  background: white;
  cursor: pointer;
  color: black;
  font-weight: bold;
  padding: 16px;
  border: none;
  border-radius: 7px;
}

.pagination button.active {
  background-color: #f0ecec;
  color: rgb(0, 0, 0);
}

.pagination button:disabled {
  cursor: not-allowed;
  opacity: 0.5;
}

.prevPage-btn {
  color:black;
}

.nextPage-btn {
  color:black;
}
</style>