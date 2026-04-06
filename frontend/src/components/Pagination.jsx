import { Pagination } from "react-bootstrap";

const PaginationComponent = ({total, curPage, onPageChange}) => {
    const getPages = () => {
        const pages = [];
        let startPage, endPage;

        if(total <= 5) {
            startPage = 1;
            endPage = total;
        } else {
            if(curPage <= 3) {
                startPage = 1;
                endPage = 5;
            } else if(curPage + 2 >= total) {
                startPage = total - 4;
                endPage = total;
            } else {
                startPage = curPage - 2;
                endPage = curPage + 2;
            }
        }

        if(startPage > 1) {
            pages.push(1);
            if(startPage > 2) {
                pages.push("...");
            }
        }

        for(let i = startPage; i <= endPage; i++) {
            pages.push(i);
        }

        if(endPage < total) {
            if(endPage < total - 1) {
                pages.push("...");
            }
            pages.push(total);
        }

        return pages;
    };

    const pages = getPages();

    return (
        <Pagination>
            <Pagination.Prev
                onClick={() => onPageChange(curPage - 1)}
                disabled={curPage === 1}
            />

            {pages.map((page, index) => (
                <Pagination.Item
                    key={index}
                    active={page === curPage}
                    onClick={() => typeof page === "number" && onPageChange(page)}
                    disabled={page === "..."}
                >
                    {page}
                </Pagination.Item>
            ))}

            <Pagination.Next
                onClick={() => onPageChange(curPage + 1)}
                disabled={curPage === total}
            />
        </Pagination>
    );
};

export default PaginationComponent;
