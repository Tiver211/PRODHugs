<template>
  <RouterLink to="/" class="wordmark"
    ><img src="/mark.svg" alt="" width="38" height="33" />PROD<span>нимашки</span></RouterLink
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
  width: clamp(26px, 4vw, 38px);
  transform: rotate(-9deg);
}
</style>
