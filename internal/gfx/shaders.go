package gfx

const rectVertexShader = `
#version 100

attribute vec2 aPosition;

uniform vec2 uScreen;
uniform vec4 uRect;

void main()
{
    vec2 position = uRect.xy + aPosition * uRect.zw;

    vec2 ndc = position / uScreen * 2.0 - 1.0;

    gl_Position = vec4(ndc.x, -ndc.y, 0.0, 1.0);
}
`

const rectFragmentShader = `
#version 100

precision mediump float;

uniform vec4 uColor;

void main()
{
    gl_FragColor = uColor;
}
`

const textVertexShader = `
#version 100

attribute vec2 aPosition;

uniform vec2 uScreen;
uniform vec4 uRect;

varying vec2 vUV;

void main()
{
    vec2 position = uRect.xy + aPosition * uRect.zw;
    vec2 ndc = position / uScreen * 2.0 - 1.0;

    vUV = aPosition;

    gl_Position = vec4(ndc.x, -ndc.y, 0.0, 1.0);
}
`

const textFragmentShader = `
#version 100

precision mediump float;

varying vec2 vUV;

uniform sampler2D uTexture;
uniform vec4 uColor;

void main()
{
    float alpha = texture2D(uTexture, vUV).a;

    gl_FragColor = vec4(uColor.rgb, uColor.a * alpha);
}
`

const textureFragmentShader = `
#version 100

precision mediump float;

varying vec2 vUV;

uniform sampler2D uTexture;

void main()
{
    gl_FragColor = texture2D(uTexture, vUV);
}
`
