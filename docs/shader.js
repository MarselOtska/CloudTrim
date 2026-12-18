// One procedural wash under the contour lines, with CSS as the fallback.
export function wash(canvas) {
  const gl = canvas.getContext("webgl", {
    antialias: false,
    premultipliedAlpha: false,
    preserveDrawingBuffer: true,
  });
  if (!gl) return () => {};
  const program = gl.createProgram();
  function attach(type, code) {
    const shader = gl.createShader(type);
    gl.shaderSource(shader, code);
    gl.compileShader(shader);
    gl.attachShader(program, shader);
  }
  attach(
    gl.VERTEX_SHADER,
    `attribute vec2 p; varying vec2 uv;
void main(){uv=p*.5+.5;gl_Position=vec4(p,0.,1.);}`,
  );
  attach(
    gl.FRAGMENT_SHADER,
    `precision mediump float;
varying vec2 uv; uniform float shift;
void main(){
vec2 p=uv;
p.y+=.085*sin(p.x*8.+shift);
float light=1.-smoothstep(.0,.68,length((p-vec2(.82,.25))*vec2(1.3,1.)));
gl_FragColor=vec4(.34,.74,.57,.29*light);
}`,
  );
  gl.linkProgram(program);
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) return () => {};
  gl.useProgram(program);
  gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
  gl.bufferData(
    gl.ARRAY_BUFFER,
    new Float32Array([-1, -1, 3, -1, -1, 3]),
    gl.STATIC_DRAW,
  );
  const pos = gl.getAttribLocation(program, "p");
  gl.enableVertexAttribArray(pos);
  gl.vertexAttribPointer(pos, 2, gl.FLOAT, false, 0, 0);
  const shift = gl.getUniformLocation(program, "shift");
  return (phase) => {
    gl.uniform1f(shift, phase);
    gl.drawArrays(gl.TRIANGLES, 0, 3);
  };
}
