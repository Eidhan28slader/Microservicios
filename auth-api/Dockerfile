FROM maven:3.9-eclipse-temurin-21
WORKDIR /app
COPY pom.xml .
RUN mvn -q dependency:go-offline
COPY src ./src
RUN mvn -q package
ENV DB_PATH=/data/auth.db
EXPOSE 8001
CMD ["java", "-jar", "target/auth-api.jar"]
