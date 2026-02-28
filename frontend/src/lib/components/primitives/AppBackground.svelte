<div class="background fixed inset-0 -z-10">
  <div class="layer circles"></div>
  <div class="layer band"></div>
</div>

<style>
  .background {
    background: linear-gradient(180deg, var(--bg-top), var(--bg-bottom));
    overflow: hidden;
  }

  .layer {
    position: absolute;
    inset: 0;
    pointer-events: none;
  }

  .circles::before,
  .circles::after {
    content: '';
    position: absolute;
    width: 420px;
    height: 420px;
    border-radius: 999px;
    filter: blur(50px);
    opacity: 0.5;
  }

  .circles::before {
    top: -120px;
    right: -80px;
    background: #d6e7ff;
  }

  .circles::after {
    bottom: -180px;
    left: -120px;
    background: #d3f0ff;
  }

  .band::before {
    content: '';
    position: absolute;
    left: 8%;
    right: 8%;
    top: 28%;
    height: 240px;
    border-radius: 90px;
    background: rgba(255, 255, 255, 0.42);
    filter: blur(30px);
    transform: rotate(-5deg);
  }
</style>
