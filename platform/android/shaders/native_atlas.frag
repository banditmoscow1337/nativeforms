#version 450

layout(location = 0) in vec2 inUV;
layout(location = 1) in vec4 inColor;

layout(set = 0, binding = 0) uniform sampler2D uTex;

layout(location = 0) out vec4 outColor;

void main() {
    float alpha = texture(uTex, inUV).r * inColor.a;
    outColor = vec4(inColor.rgb * alpha, alpha);
}
