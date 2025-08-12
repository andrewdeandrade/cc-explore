-- Sample data creation script for development and simulation testing
-- This script creates 50 sample sensors for development/testing purposes

DO $$
DECLARE
    animal_names TEXT[] := ARRAY[
        'Elephant', 'Tiger', 'Penguin', 'Dolphin', 'Eagle',
        'Wolf', 'Kangaroo', 'Panda', 'Giraffe', 'Octopus',
        'Falcon', 'Whale', 'Fox', 'Bear', 'Cheetah',
        'Owl', 'Shark', 'Rabbit', 'Turtle', 'Hawk'
    ];
    types sensor_type[] := ARRAY['gps_tracker', 'weather_station', 'vehicle_tracker', 'iot_device'];
    statuses sensor_status[] := ARRAY['active', 'inactive', 'maintenance'];
    i INTEGER;
    animal_name TEXT;
    sensor_type_val sensor_type;
    sensor_status_val sensor_status;
    random_lat DOUBLE PRECISION;
    random_lng DOUBLE PRECISION;
BEGIN
    -- Only create sample data if no sensors exist
    IF (SELECT COUNT(*) FROM sensors) = 0 THEN
        FOR i IN 1..50 LOOP
            animal_name := animal_names[1 + floor(RANDOM() * array_length(animal_names, 1))::INTEGER];
            sensor_type_val := types[1 + floor(RANDOM() * array_length(types, 1))::INTEGER];
            sensor_status_val := statuses[1 + floor(RANDOM() * array_length(statuses, 1))::INTEGER];
            
            -- Generate random coordinates (roughly covering world)
            random_lat := -90 + (RANDOM() * 180);
            random_lng := -180 + (RANDOM() * 360);
            
            INSERT INTO sensors (
                name, 
                description, 
                type, 
                status, 
                latitude, 
                longitude, 
                altitude,
                battery_level, 
                firmware_version, 
                owner_id,
                metadata
            ) VALUES (
                animal_name || '-' || i,
                'Sample sensor for testing and development',
                sensor_type_val,
                sensor_status_val,
                random_lat,
                random_lng,
                RANDOM() * 1000, -- Random altitude up to 1000m
                50 + (RANDOM() * 50), -- Battery between 50-100%
                '1.' || (RANDOM() * 10)::INTEGER || '.' || (RANDOM() * 10)::INTEGER,
                'test-owner-' || ((RANDOM() * 5)::INTEGER + 1),
                ('{"region": "test", "deployment": "development", "sensor_id": "' || i || '"}')::JSONB
            );
        END LOOP;
        
        RAISE NOTICE 'Created 50 sample sensors for development';
    ELSE
        RAISE NOTICE 'Skipping sample data creation - % sensors already exist', (SELECT COUNT(*) FROM sensors);
    END IF;
END $$;