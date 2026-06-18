IMG_FOLDER := "offen"
REMOTE_IMG_NAME := "docker-volume-backup"
DOCKER_REGISTRY_HOST := "docker-registry.streammapp.com"
# PLATFORMS := "linux/amd64,linux/arm64"
PLATFORMS := "linux/amd64"
BUILDX_BUILDER := "multiarch"

buildx-setup:
    docker buildx inspect {{ BUILDX_BUILDER }} > /dev/null 2>&1 || \
        docker buildx create --name {{ BUILDX_BUILDER }} --driver docker-container --bootstrap
    docker buildx use {{ BUILDX_BUILDER }}

# Build multi-arch image and push to registry
buildx-push tag: buildx-setup
    docker buildx build \
        --platform {{ PLATFORMS }} \
        -t {{ DOCKER_REGISTRY_HOST }}/{{ IMG_FOLDER }}/{{ REMOTE_IMG_NAME }}:{{ tag }} \
        --push .
