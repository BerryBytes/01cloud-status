import { useState } from "react";
import { useNavigate } from "react-router-dom";


const ApiPage = () => {
    const [apiURL, setApiURL] = useState("http://localhost:8080");
    const navigate = useNavigate();

    const handleInputChange = (e) => {
        setApiURL(e.target.value);
    };

    const handleSubmit = (e) => {
        e.preventDefault();

        localStorage.setItem("API_URL", apiURL);
        navigate("/status");
    };

    return (
        <>
        <div className="col-md-12">
        <div className="card card-container">
            <div className="container mt-5">
                <h2>Enter API URL</h2>
                <form onSubmit={handleSubmit}>

                    <div className="mb-3">
                        <input
                            type="text"
                            id="url"
                            name="url"
                            value={apiURL}
                            onChange={handleInputChange}
                            className="form-control"
                            required
                        />
                    </div>

                    <button type="submit" className="btn btn-primary">Confirm</button>
                </form>
            </div>
        </div>
        </div>
        </>
    );
};

export default ApiPage;
