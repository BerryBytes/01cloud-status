import { useEffect, useState } from "react";
import "bootstrap/dist/css/bootstrap.min.css";
const HealthStatus = () => {
  const [data, setData] = useState([]);

  const fetchStatus = async () => {
    const response = await fetch("/api/v1");
    const result = await response.json();
    setData(result);
  };

  useEffect(() => {
    fetchStatus();

    const intervalId = setInterval(fetchStatus, 5000);

    return () => clearInterval(intervalId);
  }, []);

  return (
      <div className="container my-5">
        <div className="row mb-4">
          <div className="col-12 text-center">
            <h1 className="mb-3">01Cloud Health Status</h1>
            <a href="/history" className="btn btn-primary">History</a>
          </div>
        </div>
        <div className="row justify-content-end"></div>
          <p className="text-center text-muted mb-5">
            {data.every(service => service.IsOperational)
              ? 'All systems are running smoothly.'
              : 'Some systems are experiencing issues.'}
          </p>
        <div className='container-fluid'>
        <div className="row justify-content-center">
          {data.map((service, index) => (
            <div key={index} className="col-md-4 col-sm-6 col-xm-12 col-lg-3 mb-4">
              <div
                className={`card border-${
                  service.Type === "Critical" ? "danger" :
                  service.Type === "Warning" ? "warning" :
                  "success"
                }`}
              >
                <div className="card-body d-flex justify-content-between align-items-center">
                  <h5 className="card-title mb-0">{service.Name}</h5>
                  <span
                    className={`badge bg-${
                      service.Type === "Critical" ? "danger" :
                      service.Type === "Warning" ? "warning" :
                      "success"
                    }`}
                  >
                    {service.Type}
                  </span>
                </div>
              </div>
            </div>
          ))}
        </div>
        <footer className="text-center mt-5">
          <p className="text-muted">
            © 2024 01Cloud. All rights reserved.
          </p>
        </footer>
        </div>
    </div>
  );
};

export default HealthStatus;
