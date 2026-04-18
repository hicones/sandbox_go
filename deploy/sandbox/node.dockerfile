FROM node:20-alpine
# The 'node' user already exists with UID 1000 in this image
USER node
WORKDIR /home/node
CMD ["node", "-"]
