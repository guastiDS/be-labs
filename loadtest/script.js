import { check, group } from 'k6';

import http from 'k6/http';

export const options = {
    vus: 1000,
    duration: '30s',
    summaryTimeUnit: 'ms',
    thresholds: {
        http_req_duration: ['p(90)<5000'],
    },
};

const URL = `${__ENV.API_BASE_URL}/private/api/settings`;

const params = {
    headers: {
        'Content-Type': 'application/json',
    }
};

export default function () {
    let body = {
        description: `description_${Math.random()}`,
        key: `key_${Math.random()}`,
        value: `value_${Math.random()}`,
    };

    group('api journey', (_) => {
        const create_response = http.post(URL, JSON.stringify(body), params);
        check(create_response, { 'created successfully': (r) => r.status >= 200 });

        const { id } = create_response.json();

        if (!id) {
            console.error('No ID returned from create response');
            return;
        }

        const find_response = http.get(URL + "/" + id, null, params);
        check(find_response, { 'retrieved successfully': (r) => r.status >= 200 });

        let bodyUpdated = create_response.json();

        if (!bodyUpdated) {
            console.error('No body returned from create response');
            return;
        }

        bodyUpdated.description = `description_updated_${Math.random()}`;

        const update_response = http.put(URL + "/" + id, JSON.stringify(bodyUpdated), params);
        check(update_response, { 'updated successfully': (r) => r.status >= 200 });

        const delete_response = http.del(URL + '/' + id, null, params);
        check(delete_response, { 'deleted successfully': (r) => r.status >= 204 });
    });
}