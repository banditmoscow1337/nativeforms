#version 450

layout(location = 0) in vec2 inPos;
layout(location = 1) in vec2 inUV;
layout(location = 2) in vec4 inColor;

layout(push_constant) uniform PushConstants {
    vec2 viewport;
} pc;

layout(location = 0) out vec2 outUV;
layout(location = 1) out vec4 outColor;

void main() {
    float x = inPos.x * 2.0 / pc.viewport.x - 1.0;
    float y = inPos.y * 2.0 / pc.viewport.y - 1.0;
    gl_Position = vec4(x, y, 0.0, 1.0);
    outUV = inUV;
    outColor = inColor;
}
