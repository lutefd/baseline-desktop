<div class="background fixed inset-0 -z-10">
  <div class="layer orb-top-right"></div>
  <div class="layer orb-bottom-left"></div>
  <div class="layer band"></div>
</div>

<style>
  .background {
    background: linear-gradient(160deg, var(--bg-top) 0%, var(--bg-bottom) 100%);
    overflow: hidden;
  }

  .layer {
    position: absolute;
    inset: 0;
    pointer-events: none;
  }

  .orb-top-right::before {
    content: '';
    position: absolute;
    width: 480px;
    height: 480px;
    border-radius: 999px;
    top: -180px;
    right: -100px;
    background: rgba(210, 215, 225, 0.45);
    filter: blur(90px);
  }

  .orb-bottom-left::before {
    content: '';
    position: absolute;
    width: 420px;
    height: 420px;
    border-radius: 999px;
    bottom: -160px;
    left: -80px;
    background: rgba(195, 198, 208, 0.50);
    filter: blur(80px);
  }

  .band::before {
    content: '';
    position: absolute;
    left: 10%;
    right: 10%;
    top: 54%;
    height: 200px;
    border-radius: 50px;
    background: linear-gradient(180deg, rgba(228, 230, 236, 0.55), rgba(204, 208, 218, 0.42));
    filter: blur(50px);
    transform: rotate(-3deg);
  }
</style>
