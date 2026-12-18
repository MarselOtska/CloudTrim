if (window.gsap && window.ScrollTrigger) {
  gsap.registerPlugin(ScrollTrigger);
  const media = gsap.matchMedia();
  media.add("(prefers-reduced-motion: no-preference)", () => {
    const story = {
      trigger: "#story",
      start: "top bottom",
      end: "bottom bottom",
      scrub: 0.45,
    };
    gsap
      .timeline({ scrollTrigger: story })
      .from(".top", { y: 76, duration: 1 }, 0)
      .from(".bottom", { y: -76, duration: 1 }, 0)
      .to(".top", { x: 24, opacity: 0.2, duration: 1 }, 1)
      .to(".bottom", { opacity: 0.3, duration: 1 }, 1);
    gsap.from(".pipeline li", {
      y: 16,
      opacity: 0.45,
      stagger: 0.13,
      duration: 0.45,
      scrollTrigger: { trigger: ".pipeline", start: "top 94%" },
    });
    gsap.to(".paper", {
      rotation: 0,
      y: 38,
      scrollTrigger: {
        trigger: ".hero",
        start: "top top",
        end: "bottom top",
        scrub: true,
      },
    });
  });
  media.add(
    "(min-width: 951px) and (pointer: fine) and (prefers-reduced-motion: no-preference)",
    () => {
      if (!window.Lenis) return;
      const scroll = new Lenis({
        autoRaf: true,
        lerp: 0.16,
        anchors: true,
        prevent: (node) => node.tagName === "DIALOG",
      });
      const dialog = document.querySelector("dialog");
      const observer = new MutationObserver(() =>
        dialog.open ? scroll.stop() : scroll.start(),
      );
      observer.observe(dialog, { attributes: true, attributeFilter: ["open"] });
      return () => {
        observer.disconnect();
        scroll.destroy();
      };
    },
  );
}
