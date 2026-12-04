"""A loopback-only S3 service for browser acceptance; never used in deployment."""
from moto.server import DomainDispatcherApplication, create_backend_app
from werkzeug.serving import run_simple

s3 = DomainDispatcherApplication(create_backend_app)


def app(environ, start_response):
    if environ.get("PATH_INFO") == "/minio/health/ready":
        start_response("200 OK", [("Content-Length", "0")])
        return []
    return s3(environ, start_response)


if __name__ == "__main__":
    run_simple("127.0.0.1", 19070, app, threaded=True, use_reloader=False)
