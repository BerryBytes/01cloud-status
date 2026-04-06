import { useEffect, useState } from "react";
import debounce from "lodash/debounce";
import PaginationComponent from "./Pagination";

const EventsPage = () => {
    const [events, setEvents] = useState([]);
    const [total, setTotal] = useState(0);
    const [loading, setLoading] = useState(false);
    const [serviceList, setServiceList] = useState([]);
    const [filters, setFilters] = useState({
        serviceName: "all",
        queryText: "",
        startDate: "",
        endDate: "",
        page: 1,
        limit: 10,
    });

    const formatDate = (ts) => {
        const date = new Date(ts);
        return {
            date: date.toLocaleDateString("en-US", {
                weekday: "short",
                year: "numeric",
                month: "short",
                day: "numeric",
            }),

            time: date.toLocaleTimeString("en-US", {
                hour: "2-digit",
                minute: "2-digit",
                second: "2-digit",
                timeZoneName: "short",
            }),
        };
    };

    useEffect(() => {
        const debouncedUpdate = debounce(async () => {
            setLoading(true);
            const query = new URLSearchParams(filters).toString();
            const response = await fetch(`/api/v1/history?${query}`);
            const data = await response.json();
            setEvents(data.logs);
            setTotal(data.count);
            setServiceList(data.service_list);
            setLoading(false);
        }, 1000);

        debouncedUpdate();

        return () => debouncedUpdate.cancel();
    }, [filters]);

    const handleInputChange = (e) => {
        setFilters({
            ...filters,
            [e.target.name]: e.target.value,
        });
    };

    const handlePageChange = (newPage) => {
        setFilters({
            ...filters,
            page: newPage,
        });
    };

    const calculateRecordRange = () => {
        const startRecord = (filters.page - 1) * filters.limit + 1;
        const endRecord = Math.min(startRecord + filters.limit - 1, total);
        return `${startRecord}-${endRecord}`;
    };


    return (
        <div className="container mt-5">
            <div className="d-flex justify-content-between align-items-center mt-4">
                <h1 className="mb-0">Logs</h1>
                <a href="/" className="btn btn-primary">Home</a>
            </div>
            <form className="my-4" onSubmit={(e) => e.preventDefault()}>
                <div className="row">
                    <div className="col-md-3 mb-3">
                        <select
                            className="form-control"
                            name="serviceName"
                            placeholder="Service Name"
                            value={filters.serviceName}
                            onChange={handleInputChange}
                        >
                            <option value={"all"}>All</option>
                            {serviceList.map((service, index) => (
                                <option key={index} value={service}>
                                    {service}
                                </option>
                            ))}
                        </select>
                    </div>

                    <div className="col-md-3 mb-3">
                        <input
                            type="text"
                            className="form-control"
                            name="queryText"
                            placeholder="Query Text"
                            value={filters.queryText}
                            onChange={handleInputChange}
                        />
                    </div>
                    <div className="col-md-3 mb-3">
                        <input
                            type="date"
                            className="form-control"
                            name="startDate"
                            value={filters.startDate}
                            onChange={handleInputChange}
                        />
                    </div>
                    <div className="col-md-3 mb-3">
                        <input
                            type="date"
                            className="form-control"
                            name="endDate"
                            value={filters.endDate}
                            onChange={handleInputChange}
                        />
                    </div>
                </div>
            </form>

            {loading ? (
                <p>Loading...</p>
            ) : (
                <table className="table table-striped">
                    <thead>
                        <tr>
                            <th>Service</th>
                            {/* <th>Type</th> */}
                            {/* <th>Count</th> */}
                            {/* <th>Operational</th> */}
                            <th>Date</th>
                            <th>Time</th>
                            { <th>Reason</th> }
                            {/* <th>Details</th> */}
                            <th>Message</th>
                        </tr>
                    </thead>
                    <tbody>
                        {events.map((event) => (
                            <tr key={event.ID}>
                                <td>{event.name}</td>
                                {/* <td>{event.type}</td> */}
                                {/* <td>{event.count}</td> */}
                                {/* <td>{event.ready_replicas}/{event.replicas}</td> */}
                                <td>{formatDate(event.created_at).date}</td>
                                <td>{formatDate(event.created_at).time}</td>
                                { <td>{event.reason}</td> }
                                {/* <td>{event.message}</td> */}
                                <td>{event.display_msg}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            )}

            <div className="d-flex justify-content-end align-items-center mt-4 mb-4">
                <div className="d-flex align-items-center">
                    <span className="me-5 mb-1">
                        Showing {calculateRecordRange()} of {total}
                    </span>
                    <PaginationComponent
                        total={Math.ceil(total / filters.limit)}
                        curPage={filters.page}
                        onPageChange={handlePageChange}
                    />
                </div>
            </div>
        </div>
    );
};

export default EventsPage;
