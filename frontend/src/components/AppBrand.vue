<template>
  <RouterLink to="/" class="wordmark"
    ><img src="/mark.svg?v=lotti" alt="" width="40" height="30" />PROD<span>нимашки</span></RouterLink
  >
</template>
<style scoped>
.wordmark {
  display: flex;
  align-items: center;
  font-size: clamp(17px, 2.4vw, 23px);
  letter-spacing: -0.055em;
  font-weight: 840;
}
.wordmark span {
  font-weight: 680;
}
.wordmark img {
  margin-right: 8px;
  width: clamp(32px, 4vw, 40px);
  height: auto;
}
</style>
