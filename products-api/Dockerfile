FROM node:22-slim
WORKDIR /app
COPY package.json .
RUN npm install
COPY index.js .
ENV DB_PATH=/data/products.db
EXPOSE 8003
CMD ["node", "index.js"]
