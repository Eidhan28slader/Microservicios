FROM python:3.12-slim
WORKDIR /app
COPY requirements.txt .
RUN pip install -r requirements.txt
COPY app.py .
ENV DB_PATH=/data/users.db
EXPOSE 8000
CMD ["python", "app.py"]
